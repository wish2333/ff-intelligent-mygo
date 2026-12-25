package uiapp

import (
	"fmt"

	"ff-intelligent-mygo/internal/model"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// Operate-mode adaptive semantic colors (accessible in both Light and Dark themes).
var (
	colCodeBg      = s.LightDark(s.Hex("#F4F6F9"), s.Hex("#14181F"))
	colDropBg      = s.LightDark(s.Hex("#F8FAFC"), s.Hex("#171C24"))
	colDropHoverBg = s.LightDark(s.Hex("#EFF6FF"), s.Hex("#17253B"))
	colSidebarBg   = s.LightDark(s.Hex("#F6F7F9"), s.Hex("#15181E"))

	colInfoBg   = s.LightDark(s.Hex("#DBEAFE"), s.Hex("#1E3A5F"))
	colInfoText = s.LightDark(s.Hex("#1D4ED8"), s.Hex("#93C5FD"))

	colSuccessBg   = s.LightDark(s.Hex("#DCFCE7"), s.Hex("#143D28"))
	colSuccessText = s.LightDark(s.Hex("#15803D"), s.Hex("#86EFAC"))

	colWarnBg   = s.LightDark(s.Hex("#FEF3C7"), s.Hex("#42300E"))
	colWarnText = s.LightDark(s.Hex("#B45309"), s.Hex("#FCD34D"))

	colDangerBg   = s.LightDark(s.Hex("#FEE2E2"), s.Hex("#45181B"))
	colDangerText = s.LightDark(s.Hex("#B91C1C"), s.Hex("#FCA5A5"))

	colNeutralBg   = s.LightDark(s.Hex("#F1F5F9"), s.Hex("#242933"))
	colNeutralText = s.LightDark(s.Hex("#475569"), s.Hex("#CBD5E1"))
)

// cardStyle returns the standard Operate-mode surface card: 12px radius + single 1px border elevation.
func cardStyle() s.Attr {
	return s.Of(
		s.Width(s.Fill),
		s.Padding(16),
		s.Gap(12),
		s.Radius(12),
		s.BorderWidth(1),
		s.BorderStyle(s.Solid),
		s.BorderColor(s.Palette.Border),
		s.Background(s.Palette.Surface),
	)
}

// pageHeader renders a clean Operate-mode page header with title and functional subtitle.
func pageHeader(title, subtitle string) {
	ui.Column().Style(s.Width(s.Fill), s.Gap(2)).Children(func() {
		ui.Text(title).Style(s.FontSize(18), s.FontWeight(s.Bold), s.TextColor(s.Palette.Text))
		if subtitle != "" {
			ui.Text(subtitle).Style(s.FontSize(12), s.TextColor(s.Palette.TextMuted))
		}
	})
}

// statePill renders a semantic high-contrast pill for task lifecycle states.
func statePill(st *AppState, state model.TaskState) {
	var bg, fg s.Color
	var label string
	switch state {
	case model.StateRunning:
		bg, fg = colInfoBg, colInfoText
		label = st.T("运行中", "Running")
	case model.StatePaused:
		bg, fg = colWarnBg, colWarnText
		label = st.T("已暂停", "Paused")
	case model.StateCompleted:
		bg, fg = colSuccessBg, colSuccessText
		label = st.T("已完成", "Completed")
	case model.StateFailed:
		bg, fg = colDangerBg, colDangerText
		label = st.T("失败", "Failed")
	case model.StateCancelled:
		bg, fg = colNeutralBg, colNeutralText
		label = st.T("已取消", "Cancelled")
	default:
		bg, fg = colNeutralBg, colNeutralText
		label = st.T("等待中", "Pending")
	}

	ui.Box().Style(
		s.PaddingX(10),
		s.PaddingY(3),
		s.Radius(999),
		s.Background(bg),
	).Children(func() {
		ui.Text(label).Style(s.FontSize(11), s.FontWeight(s.Semibold), s.TextColor(fg))
	})
}

// commandPreviewCard renders a unified monospace command preview card with one-click Copy.
func commandPreviewCard(st *AppState, title string, cmdText string, errMsg string, warnMsg string) {
	ui.Column().Style(cardStyle()).Children(func() {
		ui.Row().Style(s.Width(s.Fill), s.Align(s.Center), s.Gap(8)).Children(func() {
			ui.Text(title).Style(s.Grow(1), s.FontSize(14), s.FontWeight(s.Semibold))
			if cmdText != "" && errMsg == "" {
				ui.Button(st.T("复制命令", "Copy Command")).OnClick(func() {
					st.CopyText(cmdText, st.T("已复制命令到剪贴板", "Command copied to clipboard"))
				})
			}
		})

		if errMsg != "" {
			ui.Box().Style(
				s.Width(s.Fill),
				s.Padding(10),
				s.Radius(8),
				s.Background(colDangerBg),
			).Children(func() {
				ui.Text(st.T("配置校验错误: ", "Validation error: ") + errMsg).Style(s.FontSize(12), s.TextColor(colDangerText))
			})
		} else {
			ui.Box().Style(
				s.Width(s.Fill),
				s.Padding(12),
				s.Radius(8),
				s.BorderWidth(1),
				s.BorderStyle(s.Solid),
				s.BorderColor(s.Palette.Border),
				s.Background(colCodeBg),
			).Children(func() {
				ui.Text(cmdText).Style(s.Font("monospace"), s.FontSize(11), s.TextColor(s.Palette.Text))
			})
		}

		if warnMsg != "" {
			ui.Box().Style(
				s.Width(s.Fill),
				s.Padding(10),
				s.Radius(8),
				s.Background(colWarnBg),
			).Children(func() {
				ui.Text(st.T("提示: ", "Note: ") + warnMsg).Style(s.FontSize(12), s.TextColor(colWarnText))
			})
		}
	})
}

// formatBytes formats byte counts into human-readable MB/GB strings.
func formatBytes(b int64) string {
	if b <= 0 {
		return "0 B"
	}
	const (
		kb = 1024.0
		mb = kb * 1024.0
		gb = mb * 1024.0
	)
	f := float64(b)
	switch {
	case f >= gb:
		return fmt.Sprintf("%.2f GB", f/gb)
	case f >= mb:
		return fmt.Sprintf("%.1f MB", f/mb)
	case f >= kb:
		return fmt.Sprintf("%.1f KB", f/kb)
	default:
		return fmt.Sprintf("%d B", b)
	}
}
