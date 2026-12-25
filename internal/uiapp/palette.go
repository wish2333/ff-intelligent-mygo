package uiapp

import (
	"fmt"
	"strings"

	"ff-intelligent-mygo/internal/preset"

	"github.com/egoist/mygo/ui"
	"github.com/egoist/mygo/ui/command"
)

// paletteItems builds the dynamic command list for the Cmd+K / Ctrl+K command palette.
func paletteItems(st *AppState) []command.Item {
	_ = st.Language.Get()
	_ = st.PresetRevision.Get()
	_ = st.Theme.Get()
	_ = st.ConfigPreviewHidden.Get()

	items := []command.Item{
		// Page navigation
		{
			ID:       "nav_queue",
			Title:    st.T("转到：任务队列", "Go to: Task Queue"),
			Detail:   st.T("查看批处理进度、筛选与多选操作", "Manage batch encoding queue and progress"),
			Keywords: "queue tasks batch 队列 任务 首页",
		},
		{
			ID:       "nav_config",
			Title:    st.T("转到：命令配置", "Go to: Command Config"),
			Detail:   st.T("转码参数、滤镜、画幅转换、裁剪与体积反算", "Transcode, filters, clip, size calculator"),
			Keywords: "config transcode filters clip crf 编码 参数 滤镜 裁剪",
		},
		{
			ID:       "nav_avsmix",
			Title:    st.T("转到：音视频混流", "Go to: Audio & Subtitles"),
			Detail:   st.T("替换音轨、软字幕封装或硬字幕烧录", "Mux external audio and embed or burn subtitles"),
			Keywords: "avsmix audio subtitle mux burn 混流 字幕 音轨",
		},
		{
			ID:       "nav_merge",
			Title:    st.T("转到：多视频合并", "Go to: Video Merge"),
			Detail:   st.T("多片段拼接与片头片尾自动合并", "Concatenate multiple clips with intro/outro"),
			Keywords: "merge concat join 合并 拼接 片头 片尾",
		},
		{
			ID:       "nav_custom",
			Title:    st.T("转到：自定义命令与媒体探测", "Go to: Custom Command & Inspector"),
			Detail:   st.T("自由编写 FFmpeg 参数或使用 ffprobe 查看流详情", "Raw FFmpeg args and ffprobe media inspector"),
			Keywords: "custom raw ffprobe inspect 自定义 探测 媒体信息",
		},
		{
			ID:       "nav_autocut",
			Title:    st.T("转到：智能剪辑 (Auto-Editor)", "Go to: Auto-Cut (Auto-Editor)"),
			Detail:   st.T("自动切除静音或静止片段", "Trim silent or static segments automatically"),
			Keywords: "autocut auto-editor silence 智能剪辑 静音 气口",
		},
		{
			ID:       "nav_settings",
			Title:    st.T("转到：设置", "Go to: Settings"),
			Detail:   st.T("外部工具路径、并发数、外观主题与系统集成", "Binaries, workers, theme, language"),
			Keywords: "settings preferences theme language doctor 设置 偏好 主题 语言",
		},

		// Queue & high-frequency actions
		{
			ID:       "action_add_files",
			Title:    st.T("导入音视频文件到队列", "Import Media Files to Queue"),
			Detail:   st.T("打开系统文件选择器并批量加入任务队列", "Open file picker and add files to queue"),
			Keywords: "add import open files 导入 添加 文件",
		},
		{
			ID:       "action_start_all",
			Title:    st.T("全部开始（启动所有等待任务）", "Start All Pending Tasks"),
			Detail:   st.T("使用当前命令配置启动队列中全部等待任务", "Start every pending task using current config"),
			Keywords: "start run encode all 开始 运行 压制",
		},
		{
			ID:       "action_stop_all",
			Title:    st.T("全部停止（取消运行中任务）", "Stop All Running Tasks"),
			Detail:   st.T("立即停止所有正在压制或暂停中的任务", "Cancel all active or paused tasks"),
			Keywords: "stop cancel abort 停止 取消",
		},
		{
			ID:       "action_clear_done",
			Title:    st.T("清理已完成与已取消任务", "Clear Finished Tasks"),
			Detail:   st.T("从队列中移除终态任务记录", "Remove completed and cancelled tasks from queue"),
			Keywords: "clear clean completed done 清理 已完成",
		},
		{
			ID:       "action_remux",
			Title:    st.T("切换为无损换封装模式 (-c copy)", "Switch to Lossless Remux (-c copy)"),
			Detail:   st.T("视频与音频流均直接拷贝，秒级重封装", "Stream copy video & audio without re-encoding"),
			Keywords: "remux copy lossless 换封装 转封装 无损",
		},
		{
			ID:       "action_preview_15s",
			Title:    st.T("试压前 15 秒样片（队列首文件）", "Encode 15s Preview Clip (Queue #1)"),
			Detail:   st.T("按当前参数快速压制 15 秒样片并自动打开检查画质", "Quickly test quality with first 15 seconds"),
			Keywords: "preview sample 15s test 试压 预览 样片",
		},
		{
			ID:       "action_toggle_preview_pane",
			Title:    st.T("折叠 / 展开右侧命令预览面板", "Toggle Command Preview Pane"),
			Detail:   st.T("在命令配置页显示或隐藏右侧固定预览分栏", "Show or hide pinned FFmpeg preview split pane"),
			Keywords: "split pane preview hide show 预览 分栏 折叠",
		},
		{
			ID:       "action_doctor",
			Title:    st.T("重新检测环境 (FFmpeg / 硬件编码器)", "Re-check Environment (Doctor)"),
			Detail:   st.T("刷新 FFmpeg、ffprobe、Auto-Editor 与硬件编码能力", "Probe local binaries and hardware encoders"),
			Keywords: "doctor check ffmpeg hw encoder 检测 环境 硬件",
		},
		{
			ID:       "action_toggle_lang",
			Title:    st.T("切换界面语言 (中文 / English)", "Toggle Language (中文 / English)"),
			Detail:   st.T("在简体中文与英文界面之间即时切换", "Switch UI language between zh-CN and en-US"),
			Keywords: "language chinese english i18n 语言 中文 英文",
		},
		{
			ID:       "action_theme_system",
			Title:    st.T("外观主题：跟随系统", "Theme: Follow System"),
			Keywords: "theme system appearance 主题 跟随系统",
		},
		{
			ID:       "action_theme_light",
			Title:    st.T("外观主题：浅色模式", "Theme: Light"),
			Keywords: "theme light appearance 主题 浅色",
		},
		{
			ID:       "action_theme_dark",
			Title:    st.T("外观主题：深色模式", "Theme: Dark"),
			Keywords: "theme dark appearance 主题 深色 暗黑",
		},
	}

	// Dynamic presets (built-in + custom)
	presets, _ := preset.List()
	for _, p := range presets {
		tag := st.T("内置预设", "Built-in")
		if !p.IsDefault {
			tag = st.T("自定义预设", "Custom")
		}
		detail := p.Description
		if detail == "" {
			detail = fmt.Sprintf("%s / %s %s", p.Config.Transcode.VideoCodec, p.Config.Transcode.AudioCodec, p.Config.Transcode.OutputExtension)
		}
		items = append(items, command.Item{
			ID:       "preset_" + p.ID,
			Title:    fmt.Sprintf("%s: %s", tag, p.Name),
			Detail:   detail,
			Keywords: strings.Join([]string{"preset", "预设", p.ID, p.Name, p.Config.Transcode.VideoCodec, p.Config.Transcode.OutputExtension}, " "),
		})
	}

	return items
}

// executePaletteCommand dispatches a selected command ID from the command palette.
func executePaletteCommand(st *AppState, id string) {
	switch {
	case strings.HasPrefix(id, "nav_"):
		st.Page.Set(strings.TrimPrefix(id, "nav_"))
	case strings.HasPrefix(id, "preset_"):
		presetID := strings.TrimPrefix(id, "preset_")
		st.ApplyPreset(presetID)
		st.Page.Set("config")
	case id == "action_add_files":
		st.Page.Set("queue")
		st.PickFiles(st.T("选择音视频文件", "Select Media Files"), true, func(files []string) {
			st.AddFiles(files)
		})
	case id == "action_start_all":
		n := st.Manager.StartAllPending(st.CurrentConfig())
		st.Notify(fmt.Sprintf(st.T("已启动 %d 个等待任务", "Started %d pending tasks"), n))
	case id == "action_stop_all":
		st.Manager.StopAll()
		st.Notify(st.T("已停止所有运行中任务", "Stopped all running tasks"))
	case id == "action_clear_done":
		n := st.Manager.ClearCompleted()
		st.Notify(fmt.Sprintf(st.T("已清理 %d 个终态任务", "Cleared %d finished tasks"), n))
	case id == "action_remux":
		st.EnableQuickRemux()
		st.Page.Set("config")
	case id == "action_preview_15s":
		st.RunPreviewClip("")
	case id == "action_toggle_preview_pane":
		st.Page.Set("config")
		st.ConfigPreviewHidden.Update(func(v bool) bool { return !v })
	case id == "action_doctor":
		st.RefreshDoctor()
		st.Notify(st.T("已完成环境重新检测", "Environment check refreshed"))
	case id == "action_toggle_lang":
		if st.Language.Get() == "en-US" {
			st.Language.Set("zh-CN")
			st.Notify("已切换为简体中文")
		} else {
			st.Language.Set("en-US")
			st.Notify("Switched language to English")
		}
	case id == "action_theme_system":
		st.ApplyTheme("system")
		st.Notify(st.T("外观已切换为跟随系统", "Theme set to System"))
	case id == "action_theme_light":
		st.ApplyTheme("light")
		st.Notify(st.T("外观已切换为浅色模式", "Theme set to Light"))
	case id == "action_theme_dark":
		st.ApplyTheme("dark")
		st.Notify(st.T("外观已切换为深色模式", "Theme set to Dark"))
	}
}

// mountCommandPalette registers the global Cmd+K / Ctrl+K shortcut and mounts the modal palette.
func mountCommandPalette(st *AppState) {
	ui.Shortcut(ui.Cmd, ui.KeyK, func() {
		st.CmdPalette.Open.Update(func(open bool) bool { return !open })
	})
	st.CmdPalette.Label = st.T("命令面板", "Command Palette")
	st.CmdPalette.Placeholder = st.T("搜索页面、预设或快捷操作…", "Search pages, presets, or actions...")
	st.CmdPalette.EmptyText = st.T("未找到匹配的命令或预设", "No matching commands or presets")
	command.Palette(st.CmdPalette, func() []command.Item {
		return paletteItems(st)
	}, func(id string) {
		executePaletteCommand(st, id)
	})
}
