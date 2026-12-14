package desk

import (
	"fmt"
	"time"

	"github.com/mihai-corder/sessiondelta/internal/delta"
)

// Demo replays the three plan scenarios. No scanner, user directory or
// external service participates. Identity, grouping and alerts use delta.
func Demo(mode string) *Model {
	if mode != "archive" && mode != "shared" {
		mode = "demo"
	}
	m := New(mode, delta.Options{Metadata: true, Titles: true})
	labels := []string{"重构支付服务与订单流程", "生成产品发布文档", "修复移动端布局问题", "迁移历史数据与索引", "搭建组件测试环境", "优化搜索结果排序", "更新开发环境配置", "整理依赖升级清单"}
	// MiB of cumulative growth. The final two full minutes are sustained.
	shape := []int64{0, 65, 175, 205, 530, 570, 592, 835, 1030, 1100, 1112, 1480, 1664, 1720, 2180, 2230, 2816, 2880, 3280, 3510, 4096}
	dbShape := []int64{0, 10, 20, 30, 70, 160, 150, 155, 178, 220, 290, 282, 315, 360, 365, 380, 410, 450, 460, 480, 512}
	origin := time.Date(2026, 1, 1, 14, 25, 0, 0, time.Local)
	uid := func(i int) string { return fmt.Sprintf("0d%06x-2030-4000-8000-%012x", i, i*57369037) }
	for tick := 0; tick <= 20; tick++ {
		at := origin.Add(time.Duration(tick) * delta.Interval)
		growth, db := shape[tick], dbShape[tick]
		free := uint64(23*delta.GiB - int64(tick)*delta.GiB/4)
		if mode == "archive" {
			growth = 0
			db = 0
			free = 23 * delta.GiB
		}
		if mode == "shared" {
			growth = 0
			db = shape[tick] * 3 / 4
			free = uint64(11*delta.GiB - int64(tick)*48*delta.MiB)
			if tick >= 19 {
				free = uint64(28-tick) * delta.GiB
			}
		}
		var files []delta.File
		titles := map[string]string{}
		add := func(i int, h delta.Header, size int64) {
			h.Start = origin.Add(-time.Duration(i) * time.Hour)
			files = append(files, delta.File{Key: delta.Identity{Index: uint64(i)}, Bytes: size * delta.MiB,
				Archived: mode == "archive" && i == 4 && tick >= 11, Mod: origin.UnixNano(), Head: h, Compressed: i%3 == 0})
		}
		for i, base := range []int64{1500, 18432, 2750, 8192, 2120, 1760, 1160, 540} {
			id := uid(i + 1)
			titles[id] = labels[i]
			if i == 0 {
				base += growth / 8
			}
			if i == 1 {
				base -= 447
			}
			add(i+1, delta.Header{ID: id, Root: id, Kind: delta.Main}, base)
			// Small independent edits make the scale difference visible.
			if mode == "demo" {
				switch i {
				case 2:
					files[i].Bytes += int64(min(tick, 13)) * 224 * 1024
				case 4:
					files[i].Bytes += int64(tick/4) * 192 * 1024
				case 5:
					files[i].Bytes += int64(max(0, tick-12)) * 56 * 1024
				}
			}
		}
		for i, size := range []int64{1120 + growth*3/8, 980 + growth*5/16, 760 + growth - growth/8 - growth*3/8 - growth*5/16} {
			add(20+i, delta.Header{ID: uid(20 + i), Parent: uid(1), Root: uid(1), Kind: delta.Spawn}, size)
		}
		for j, root := range []int{2, 2, 3, 3, 5, 5, 5, 5, 7} {
			kind := delta.Spawn
			parent := uid(root)
			if j == 1 || j == 7 {
				kind = delta.Guardian
				parent = uid(29 + j)
			}
			add(30+j, delta.Header{ID: uid(30 + j), Parent: parent, Root: uid(root), Kind: kind}, int64(200+47*j))
		}
		for j, n := range []int64{5800 + db, 1620, 640} {
			files = append(files, delta.File{Key: delta.Identity{Index: uint64(60 + j)}, Bytes: n * delta.MiB, DB: []string{"logs.sqlite", "state.sqlite", "history.sqlite"}[j]})
		}
		s := delta.NewSnapshot(at, files, &free)
		s.Titles = titles
		m.Add(s)
		if tick == 11 && mode == "archive" {
			m.Moved(at)
		}
	}
	return m
}
