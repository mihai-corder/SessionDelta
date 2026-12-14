package delta

import (
	"bufio"
	"encoding/json"
	"errors"
	"io"
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"sync"
	"syscall"
	"time"
	"unicode"
	"unsafe"

	"github.com/klauspost/compress/zstd"
	"golang.org/x/sys/windows"
)

const unsafeAttrs = windows.FILE_ATTRIBUTE_REPARSE_POINT | windows.FILE_ATTRIBUTE_OFFLINE |
	windows.FILE_ATTRIBUTE_RECALL_ON_OPEN | windows.FILE_ATTRIBUTE_RECALL_ON_DATA_ACCESS

type Options struct {
	Home             string
	Metadata, Titles bool
}
type Scanner struct {
	opt       Options
	decoder   *zstd.Decoder
	cache     map[Identity]cachedHead
	hint      int
	refreshed time.Time
}
type cachedHead struct {
	bytes, mod int64
	compressed bool
	head       Header
	issue      string
}

type candidate struct {
	aliases uint32
	file    File
	path    string
}

var errUnsafe = errors.New("unsafe_path")

func NewScanner(opt Options) (*Scanner, error) {
	if opt.Home == "" {
		return nil, errors.New("missing_home")
	}
	path, err := filepath.Abs(opt.Home)
	if err != nil || len(filepath.VolumeName(path)) != 2 || len(path) <= 3 || strings.Contains(path[2:], ":") {
		return nil, errUnsafe
	}
	opt.Titles = opt.Titles && opt.Metadata
	drive, _ := windows.UTF16PtrFromString(path[:3])
	var fs [64]uint16
	if windows.GetDriveType(drive) != windows.DRIVE_FIXED || windows.GetVolumeInformation(drive, nil, 0, nil, nil, nil, &fs[0], uint32(len(fs))) != nil || windows.UTF16ToString(fs[:]) != "NTFS" {
		return nil, errors.New("requires_fixed_ntfs")
	}
	for dir := path; len(dir) > 3; dir = filepath.Dir(dir) {
		attr, e := attributes(dir)
		if e != nil || attr&windows.FILE_ATTRIBUTE_DIRECTORY == 0 {
			return nil, errors.New("home_unavailable")
		}
		if attr&unsafeAttrs != 0 {
			return nil, errUnsafe
		}
	}
	// Windows may supply an 8.3 parent in TEMP or CODEX_HOME. Expand only
	// the checked home, once. Keep the exact final-handle check for every
	// content read, including when the long name cannot be obtained.
	opt.Home = path
	if opt.Metadata {
		p, err := windows.UTF16PtrFromString(path)
		if err != nil {
			return nil, errUnsafe
		}
		if size, err := windows.GetLongPathName(p, nil, 0); err == nil && size > 0 {
			buf := make([]uint16, size)
			if n, err := windows.GetLongPathName(p, &buf[0], size); err == nil && n > 0 && n < size {
				opt.Home = windows.UTF16ToString(buf[:n])
			}
		}
	}
	s := &Scanner{opt: opt}
	if opt.Metadata {
		s.decoder, err = newDecoder()
		if err != nil {
			return nil, errors.New("decoder_init_failed")
		}
	}
	return s, nil
}

func (s *Scanner) Close() {
	if s.decoder != nil {
		s.decoder.Close()
	}
}

func attributes(path string) (uint32, error) {
	p, err := windows.UTF16PtrFromString(path)
	if err != nil {
		return 0, err
	}
	return windows.GetFileAttributes(p)
}

// Revalidate the final handle before any content read. Sharing delete/write
// allows the owner to rotate its files while we hold a short-lived handle.
func openLocal(path string, content bool) (*os.File, File, error) {
	var f File
	p, e := windows.UTF16PtrFromString(path)
	if e != nil {
		return nil, f, e
	}
	access := uint32(windows.FILE_READ_ATTRIBUTES)
	if content {
		access = windows.GENERIC_READ
	}
	h, e := windows.CreateFile(p, access, windows.FILE_SHARE_READ|windows.FILE_SHARE_WRITE|windows.FILE_SHARE_DELETE, nil, windows.OPEN_EXISTING, windows.FILE_FLAG_OPEN_REPARSE_POINT, 0)
	if e != nil {
		return nil, f, e
	}
	var info windows.ByHandleFileInformation
	if windows.GetFileInformationByHandle(h, &info) != nil || info.FileAttributes&(unsafeAttrs|windows.FILE_ATTRIBUTE_DIRECTORY) != 0 {
		windows.CloseHandle(h)
		return nil, f, errUnsafe
	}
	if content {
		buf := make([]uint16, len(path)+12)
		count, e := windows.GetFinalPathNameByHandle(h, &buf[0], uint32(len(buf)), 0)
		if e != nil || int(count) >= len(buf) || !strings.EqualFold(windows.UTF16ToString(buf), "\\\\?\\"+path) {
			windows.CloseHandle(h)
			return nil, f, errUnsafe
		}
	}
	f.links = info.NumberOfLinks
	f.Key = Identity{info.VolumeSerialNumber, uint64(info.FileIndexHigh)<<32 | uint64(info.FileIndexLow), info.CreationTime.Nanoseconds()}
	f.Bytes = int64(info.FileSizeHigh)<<32 | int64(info.FileSizeLow)
	f.Mod = info.LastWriteTime.Nanoseconds()
	if f.Key.Index == 0 || f.Bytes < 0 {
		windows.CloseHandle(h)
		return nil, f, errUnsafe
	}
	if !content && info.FileAttributes&(windows.FILE_ATTRIBUTE_COMPRESSED|windows.FILE_ATTRIBUTE_SPARSE_FILE) == 0 {
		var standard struct {
			Alloc, EOF        int64
			Links             uint32
			Delete, Directory byte
			Pad               uint16
		}
		if windows.GetFileInformationByHandleEx(h, windows.FileStandardInfo, (*byte)(unsafe.Pointer(&standard)), uint32(unsafe.Sizeof(standard))) == nil && standard.Alloc >= 0 {
			f.Allocated = &standard.Alloc
		}
	}
	if !content {
		windows.CloseHandle(h)
		return nil, f, nil
	}
	return os.NewFile(uintptr(h), path), f, nil
}

func family(name string) string {
	for _, suffix := range []string{".sqlite", ".sqlite-wal", ".sqlite-shm", ".sqlite-journal"} {
		if strings.HasSuffix(name, suffix) {
			return strings.TrimSuffix(name, suffix) + ".sqlite"
		}
	}
	return ""
}
func (s *Snapshot) gap(code string) { s.Gaps++; s.Warnings[code]++ }

func inventory(home string, snap *Snapshot, hint int) map[Identity]candidate {
	entries := make(map[Identity]candidate, hint)
	roots := 0
	var visit func(string, bool, bool, int)
	visit = func(dir string, db, arch bool, depth int) {
		if depth > 48 {
			snap.gap("depth_limit")
			return
		}
		a, e := attributes(dir)
		if e != nil {
			if depth != 0 || !os.IsNotExist(e) {
				snap.gap("directory_unavailable")
			}
			return
		}
		if a&unsafeAttrs != 0 || a&windows.FILE_ATTRIBUTE_DIRECTORY == 0 {
			snap.gap("unsafe_directory")
			return
		}
		list, e := os.ReadDir(dir)
		if e != nil {
			snap.gap("directory_unavailable")
			return
		}
		if !db && depth == 0 {
			roots++
		}
		for _, item := range list {
			path := filepath.Join(dir, item.Name())
			name := strings.ToLower(item.Name())
			dbKey := ""
			if db {
				dbKey = family(name)
				if dbKey == "" {
					continue
				}
				if dir != home {
					dbKey = "sqlite/" + dbKey
				}
			} else if item.Type()&(os.ModeSymlink|os.ModeIrregular) != 0 {
				snap.gap("reparse_skipped")
				continue
			} else if item.IsDir() {
				visit(path, false, arch, depth+1)
				continue
			} else if !strings.HasSuffix(name, ".jsonl") && !strings.HasSuffix(name, ".jsonl.zst") {
				continue
			}
			// ReadDir already returned the attribute flags on Windows. The
			// opened handle below still rechecks them and file identity.
			entry, e := item.Info()
			if e != nil {
				snap.gap("file_skipped")
				continue
			}
			attr, ok := entry.Sys().(*syscall.Win32FileAttributeData)
			if !ok || attr.FileAttributes&unsafeAttrs != 0 {
				snap.gap("file_skipped")
				continue
			}
			_, f, e := openLocal(path, false)
			if e != nil {
				snap.gap("stat_failed")
				continue
			}
			f.DB = dbKey
			f.Compressed = strings.HasSuffix(name, ".zst")
			f.Archived = arch
			if prev, ok := entries[f.Key]; ok {
				snap.Duplicates++
				prev.aliases++
				entries[f.Key] = prev
				if prev.file.DB != dbKey || prev.file.Compressed != f.Compressed {
					prev.file.Issue = "alias_conflict"
					entries[f.Key] = prev
					snap.gap("incompatible_alias")
				}
				continue
			}
			entries[f.Key] = candidate{file: f, path: path, aliases: 1}
		}
	}
	visit(filepath.Join(home, "sessions"), false, false, 0)
	visit(filepath.Join(home, "archived_sessions"), false, true, 0)
	if roots == 0 {
		snap.gap("no_session_directory")
	}
	visit(home, true, false, 0)
	visit(filepath.Join(home, "sqlite"), true, false, 0)
	return entries
}

func (s *Scanner) Scan() *Snapshot {
	snap := &Snapshot{At: time.Now(), Warnings: map[string]int{}}
	home := s.opt.Home
	var free uint64
	p, _ := windows.UTF16PtrFromString(home[:3])
	if windows.GetDiskFreeSpaceEx(p, &free, nil, nil) == nil {
		snap.Free = &free
	} else {
		snap.Warnings["volume_unavailable"]++
	}
	for dir := home; len(dir) > 3; dir = filepath.Dir(dir) {
		if a, e := attributes(dir); e != nil || a&unsafeAttrs != 0 {
			snap.gap("home_unavailable")
			return snap
		}
	}
	entries := inventory(home, snap, s.hint)
	s.hint = len(entries)
	snap.Files = make([]File, 0, len(entries))
	var pending []candidate
	if snap.At.Sub(s.refreshed) >= 5*time.Minute || snap.At.Before(s.refreshed) {
		s.cache = nil
		s.refreshed = snap.At
	}
	for _, c := range entries {
		f := c.file
		// A link not accounted for in the allowlisted inventory could point
		// to an excluded file. Count length only, never inspect its content.
		if s.opt.Metadata && f.DB == "" && f.links != c.aliases {
			f.Issue = "unverified_link"
			delete(s.cache, f.Key)
			snap.Gaps++ // finalize records the issue once per file
		}
		if s.opt.Metadata && f.DB == "" && f.Issue == "" {
			if old, ok := s.cache[f.Key]; ok && old.bytes == f.Bytes && old.mod == f.Mod && old.compressed == f.Compressed {
				f.Head, f.Issue = old.head, old.issue
			} else {
				if pending == nil {
					pending = make([]candidate, 0, max(1, len(entries)-len(s.cache)))
				}
				pending = append(pending, c)
				continue
			}
		}
		snap.Files = append(snap.Files, f)
	}
	for key := range s.cache {
		if c, ok := entries[key]; !ok || c.file.DB != "" || c.file.Issue != "" {
			delete(s.cache, key)
		}
	}
	if len(pending) > 0 {
		snap.Reads = len(pending)
		s.readBatch(pending)
		if s.cache == nil {
			s.cache = make(map[Identity]cachedHead, len(pending))
		}
		for _, c := range pending {
			f := c.file
			if f.Issue != "unreadable_header" && f.Issue != "changed_during_scan" && f.Issue != "read_error" {
				s.cache[f.Key] = cachedHead{f.Bytes, f.Mod, f.Compressed, f.Head, f.Issue}
			} else {
				delete(s.cache, f.Key)
			}
			snap.Files = append(snap.Files, f)
		}
	}
	snap.finalize()
	if s.opt.Titles {
		snap.Titles = titles(home, snap)
	}
	return snap
}

// Only parallelise large cold batches. Each worker owns its decoder and
// scratch buffer. Index assignment is disjoint and the cache is updated
// serially only after all workers return.
func (s *Scanner) readBatch(batch []candidate) {
	n := min(3, runtime.GOMAXPROCS(0), 1+len(batch)/128)
	var wg sync.WaitGroup
	work := func(offset int, dec *zstd.Decoder) {
		buf := make([]byte, MaxHeader)
		for i := offset; i < len(batch); i += n {
			c := &batch[i]
			f := &c.file
			fh, check, e := openLocal(c.path, true)
			if e != nil {
				f.Issue = "unreadable_header"
				continue
			}
			if check.Key != f.Key || check.links != c.aliases || check.Bytes != f.Bytes || check.Mod != f.Mod {
				f.Issue = "changed_during_scan"
			} else {
				f.Head, f.Issue = readInto(fh, f.Compressed, dec, buf)
			}
			fh.Close()
		}
	}
	for i := 1; i < n; i++ {
		wg.Add(1)
		go func(offset int) {
			defer wg.Done()
			dec, err := newDecoder()
			if err != nil {
				for j := offset; j < len(batch); j += n {
					batch[j].file.Issue = "read_error"
				}
				return
			}
			defer dec.Close()
			work(offset, dec)
		}(i)
	}
	work(0, s.decoder)
	wg.Wait()
}

func titles(home string, s *Snapshot) map[string]string {
	result := map[string]string{}
	path := filepath.Join(home, "session_index.jsonl")
	if a, e := attributes(path); e != nil || a&unsafeAttrs != 0 {
		s.Warnings["index_unavailable"]++
		return result
	}
	fh, meta, e := openLocal(path, true)
	if e != nil {
		s.Warnings["index_unavailable"]++
		return result
	}
	defer fh.Close()
	const capIndex = 32 << 20
	if meta.links != 1 {
		s.Warnings["index_unavailable"]++
		return result
	}
	if meta.Bytes > capIndex {
		s.Warnings["index_limit"]++
		return result
	}
	r := bufio.NewScanner(io.LimitReader(fh, capIndex))
	for r.Scan() {
		var rec struct {
			ID   string
			Name string `json:"thread_name"`
		}
		if json.Unmarshal(r.Bytes(), &rec) != nil {
			s.Warnings["malformed_index_entry"]++
			continue
		}
		id := strings.ToLower(rec.ID)
		if s.Tree.Nodes[id] == nil {
			continue
		}
		// Prevent terminal escapes, bidi overrides and line injection.
		name := strings.Map(func(r rune) rune {
			if !unicode.IsPrint(r) {
				return ' '
			}
			return r
		}, rec.Name)
		chars := []rune(strings.Join(strings.Fields(name), " "))
		if len(chars) > 160 {
			chars = append(chars[:160], '…')
		}
		if len(chars) > 0 {
			result[id] = string(chars)
		}
	}
	if r.Err() != nil {
		s.Warnings["partial_index"]++
	}
	return result
}
