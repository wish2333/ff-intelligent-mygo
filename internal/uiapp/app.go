package uiapp

import (
	"fmt"

	"github.com/egoist/mygo"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// Run launches the FF Intelligent MyGo Native UI desktop application.
func Run() error {
	mygo.App.WhenReady(func() {
		var win *mygo.Window
		win = mygo.NewWindow(mygo.WindowOptions{
			Title:  "FF Intelligent",
			Width:  1220,
			Height: 780,
			Content: ui.View(func() {
				st := NewAppState()
				st.nativeRuntime = true
				st.window = win
				st.ApplyTheme(st.Theme.Get())
				renderShell(st)
			}),
		})
	})
	return mygo.App.Run()
}

// RootView renders the main 7-page desktop shell for headless testing and previews.
func RootView() {
	st := NewAppState()
	st.ApplyTheme(st.Theme.Get())
	renderShell(st)
}

type navItem struct {
	id   string
	zh   string
	en   string
	icon *ui.SVG
}

func renderShell(st *AppState) {
	primaryNav := []navItem{
		{id: "queue", zh: "任务队列", en: "Task Queue", icon: icoQueue},
		{id: "config", zh: "命令配置", en: "Command Config", icon: icoSliders},
		{id: "avsmix", zh: "音视频混流", en: "Audio & Subtitles", icon: icoAvsMix},
		{id: "merge", zh: "多视频合并", en: "Video Merge", icon: icoMerge},
		{id: "custom", zh: "自定义命令", en: "Custom Command", icon: icoTerminal},
		{id: "autocut", zh: "智能剪辑", en: "Auto-Cut", icon: icoScissors},
	}

	ui.Row().Style(
		s.Width(s.Fill),
		s.Height(s.Fill),
		s.Background(s.Palette.Background),
	).Children(func() {
		// Left Navigation Sidebar (Operate mode: distinct cool-neutral layer + 1px divider)
		ui.Column().Style(
			s.Width(224),
			s.Height(s.Fill),
			s.Padding(14),
			s.Gap(10),
			s.Background(colSidebarBg),
			s.BorderWidth(0, 1, 0, 0),
			s.BorderStyle(s.Solid),
			s.BorderColor(s.Palette.Border),
		).Children(func() {
			// Brand header
			ui.Row().Style(s.Width(s.Fill), s.Align(s.Center), s.Gap(8), s.PaddingX(6), s.PaddingY(4)).Children(func() {
				ui.Icon(icoFilm).Style(s.Width(18), s.Height(18), s.TextColor(s.Palette.Accent))
				ui.Column().Style(s.Gap(1)).Children(func() {
					ui.Text("FF Intelligent").Style(s.FontSize(15), s.FontWeight(s.Bold), s.TextColor(s.Palette.Text))
					ui.Text("v0.2 · Native").Style(s.FontSize(10), s.TextColor(s.Palette.TextMuted))
				})
			})
			ui.Divider()

			// Primary navigation items with active pill & live count badges
			ui.Dynamic(func() {
				activePage := st.Page.Get()
				_ = st.Language.Get()
				_ = st.Revision.Get()
				qSum := st.Queue.Summary()
				mergeCount := len(st.MergeFiles.Get())

				ui.Column().Style(s.Width(s.Fill), s.Gap(4)).Children(func() {
					for _, item := range primaryNav {
						it := item
						badge := ""
						if it.id == "queue" && qSum.Total > 0 {
							if qSum.Running > 0 {
								badge = fmt.Sprintf("%d/%d", qSum.Running, qSum.Total)
							} else {
								badge = fmt.Sprintf("%d", qSum.Total)
							}
						} else if it.id == "merge" && mergeCount > 0 {
							badge = fmt.Sprintf("%d", mergeCount)
						}
						renderNavRow(st, it, activePage == it.id, badge)
					}

					ui.Box().Style(s.Height(6))
					ui.Divider()
					ui.Box().Style(s.Height(4))

					renderNavRow(st, navItem{id: "settings", zh: "设置", en: "Settings", icon: icoSettings}, activePage == "settings", "")
				})
			})

			ui.Spacer()
			ui.Divider()

			// Compact CLI copyable hint at bottom of sidebar
			ui.Column().Style(s.Width(s.Fill), s.Gap(4), s.PaddingX(6)).Children(func() {
				ui.Text(st.T("Agent 无头 CLI", "Agent Headless CLI")).Style(s.FontSize(11), s.FontWeight(s.Semibold), s.TextColor(s.Palette.TextMuted))
				ui.Text("ff-intelligent guide --json").Style(s.Font("monospace"), s.FontSize(10), s.TextColor(s.Palette.TextMuted))
			})
		})

		// Right Main Content Area
		ui.Column().Style(s.Grow(1), s.Height(s.Fill)).Children(func() {
			// Top Status Strip (pinned, clean single-line status + KeepAwake + Toast)
			ui.Row().Style(
				s.Width(s.Fill),
				s.PaddingX(24),
				s.PaddingY(10),
				s.Align(s.Center),
				s.Gap(10),
				s.Background(s.Palette.Surface),
				s.BorderWidth(0, 0, 1, 0),
				s.BorderStyle(s.Solid),
				s.BorderColor(s.Palette.Border),
			).Children(func() {
				ui.Text(st.DoctorSummary).Style(s.Grow(1), s.FontSize(11), s.TextColor(s.Palette.TextMuted))
				ui.Dynamic(func() {
					if st.KeepAwakeActive.Get() {
						ui.Box().Style(s.PaddingX(8), s.PaddingY(2), s.Radius(999), s.Background(colInfoBg)).Children(func() {
							ui.Text(st.T("防休眠已开启", "KeepAwake On")).Style(s.FontSize(11), s.FontWeight(s.Semibold), s.TextColor(colInfoText))
						})
					}
				})
				ui.Dynamic(func() {
					msg := st.ToastMsg.Get()
					if msg == "" {
						return
					}
					ui.Box().Style(s.PaddingX(10), s.PaddingY(3), s.Radius(999), s.Background(colSuccessBg)).Children(func() {
						ui.Text(msg).Style(s.FontSize(11), s.FontWeight(s.Semibold), s.TextColor(colSuccessText))
					})
				})
			})

			// Scrollable page body
			ui.ScrollView().Style(s.Grow(1), s.Width(s.Fill)).Children(func() {
				ui.Column().Style(s.Width(s.Fill), s.Padding(24), s.Gap(16)).Children(func() {
					ui.Dynamic(func() {
						page := st.Page.Get()
						_ = st.Language.Get()
						switch page {
						case "config":
							renderConfigPage(st)
						case "avsmix":
							renderAvsMixPage(st)
						case "merge":
							renderMergePage(st)
						case "custom":
							renderCustomCommandPage(st)
						case "autocut":
							renderAutoCutPage(st)
						case "settings":
							renderSettingsPage(st)
						default:
							renderQueuePage(st)
						}
					})
				})
			})
		})
	})
}

func renderNavRow(st *AppState, item navItem, active bool, badge string) {
	bg := s.Color{}
	textCol := s.Palette.Text
	weight := s.Medium
	if active {
		bg = s.Palette.Selection
		textCol = s.Palette.Accent
		weight = s.Semibold
	}

	el := ui.ButtonBase().Style(
		s.Width(s.Fill),
		s.PaddingX(10),
		s.PaddingY(8),
		s.Radius(8),
		s.Cursor(s.CursorPointer),
		s.Background(bg),
		s.Hover(s.Background(s.Palette.SurfaceHover)),
	).OnClick(func() {
		st.Page.Set(item.id)
	})

	el.Children(func() {
		ui.Row().Style(s.Width(s.Fill), s.Align(s.Center), s.Gap(10)).Children(func() {
			ui.Icon(item.icon).Style(s.Width(16), s.Height(16), s.TextColor(textCol))
			ui.Text(st.T(item.zh, item.en)).Style(s.Grow(1), s.FontSize(13), s.FontWeight(weight), s.TextColor(textCol))
			if badge != "" {
				ui.Box().Style(s.PaddingX(7), s.PaddingY(1), s.Radius(999), s.Background(colNeutralBg)).Children(func() {
					ui.Text(badge).Style(s.FontSize(10), s.FontWeight(s.Semibold), s.TextColor(colNeutralText))
				})
			}
		})
	})
}
