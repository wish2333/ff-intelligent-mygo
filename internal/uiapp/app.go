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
			Title:         "FF Intelligent",
			Width:         1280,
			Height:        800,
			TitleBarStyle: mygo.TitleBarHiddenInset,
			Vibrancy:      mygo.VibrancySidebar,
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
	c := ui.Current()
	vibrant := c.Vibrancy()
	titleBar := c.TitleBar()

	// Allow native window vibrancy material to show behind transparent sidebar when available
	c.Root().Style(s.Dynamic(func() s.Attr {
		if vibrant.Get() {
			return s.Background(s.Transparent)
		}
		return s.Attr{}
	}))

	// Native bottom-right toast stack (auto-dismiss, hover-pause, stacked)
	ui.ToastViewport(func(v ui.Element) {
		v.Style(s.Position(s.Absolute), s.Right(20), s.Bottom(20), s.Align(s.End))
	})

	// Global Cmd+K / Ctrl+K command palette & standalone floating video preview modal
	mountCommandPalette(st)
	mountPreviewDialog(st)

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
	).Children(func() {
		// Left Navigation Sidebar (translucent macOS sidebar vibrancy when supported, solid fallback otherwise)
		ui.Column().Style(
			s.Width(224),
			s.Height(s.Fill),
			s.Padding(14),
			s.Gap(10),
			s.BorderWidth(0, 1, 0, 0),
			s.BorderStyle(s.Solid),
			s.BorderColor(s.Palette.Border),
			s.Dynamic(func() s.Attr {
				if vibrant.Get() {
					return s.Background(s.Transparent)
				}
				return s.Background(colSidebarBg)
			}),
		).Children(func() {
			// Traffic-light clearance strip on hiddenInset titlebar windows (draggable)
			ui.Box().DragWindow().Style(s.Width(s.Fill), s.Dynamic(func() s.Attr {
				b := titleBar.Get()
				if b.Bottom > 0 {
					return s.Height(b.Bottom + 4)
				}
				return s.Height(0)
			}))

			// Brand header (also draggable window chrome)
			ui.Row().DragWindow().Style(s.Width(s.Fill), s.Align(s.Center), s.Gap(8), s.PaddingX(6), s.PaddingY(4)).Children(func() {
				ui.Icon(icoFilm).Style(s.Width(18), s.Height(18), s.TextColor(s.Palette.Accent))
				ui.Column().Style(s.Gap(1)).Children(func() {
					ui.Text("FF Intelligent").Style(s.FontSize(15), s.FontWeight(s.Bold), s.TextColor(s.Palette.Text))
					ui.Text("v0.2 · Native").Style(s.FontSize(10), s.TextColor(s.Palette.TextMuted))
				})
			})
			ui.Divider()

			// Primary navigation items with active pill & live count badges (only rebuilds on structural Revision, not progress ticks)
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

			// Clean clickable CLI / Agent mode hint at bottom of sidebar
			ui.ButtonBase().Style(
				s.Width(s.Fill),
				s.PaddingX(8),
				s.PaddingY(6),
				s.Radius(8),
				s.Cursor(s.CursorPointer),
				s.Hover(s.Background(s.Palette.SurfaceHover)),
			).OnClick(func() {
				st.CopyText("ff-intelligent guide --json", st.T("已复制命令行引导指令", "Copied CLI guide command"))
			}).Children(func() {
				ui.Column().Style(s.Width(s.Fill), s.Gap(2)).Children(func() {
					ui.Text(st.T("命令行 / Agent 模式", "CLI & Agent Mode")).Style(s.FontSize(11), s.FontWeight(s.Semibold), s.TextColor(s.Palette.TextMuted))
					ui.Text(st.T("点击复制无头调用引导", "Click to copy CLI guide")).Style(s.FontSize(10), s.TextColor(s.Palette.TextMuted))
				})
			})
		})

		// Right Main Content Area (always solid background for crisp readability over vibrancy)
		ui.Column().Style(
			s.Grow(1),
			s.Height(s.Fill),
			s.MinWidth(0),
			s.Background(s.Palette.Background),
		).Children(func() {
			// Top Status Strip (pinned & draggable: Doctor summary + KeepAwake + Cmd+K trigger)
			ui.Row().DragWindow().Style(
				s.Width(s.Fill),
				s.PaddingX(24),
				s.PaddingY(10),
				s.Align(s.Center),
				s.Gap(10),
				s.Background(s.Palette.Surface),
				s.BorderWidth(0, 0, 1, 0),
				s.BorderStyle(s.Solid),
				s.BorderColor(s.Palette.Border),
				s.Dynamic(func() s.Attr {
					b := titleBar.Get()
					if b.Right > 0 {
						return s.Padding(10, max(24, b.Right+12), 10, 24)
					}
					return s.Attr{}
				}),
			).Children(func() {
				ui.ButtonBase().Style(
					s.PaddingX(6),
					s.PaddingY(3),
					s.Radius(6),
					s.Cursor(s.CursorPointer),
					s.Hover(s.Background(s.Palette.SurfaceHover)),
				).OnClick(func() {
					st.Page.Set("settings")
				}).Children(func() {
					ui.Text(st.DoctorShortSummary).Style(s.FontSize(11), s.FontWeight(s.Medium), s.TextColor(s.Palette.TextMuted), s.SingleLine(true))
				})
				ui.Spacer()
				ui.Dynamic(func() {
					if st.KeepAwakeActive.Get() {
						ui.Box().Style(s.PaddingX(8), s.PaddingY(2), s.Radius(999), s.Background(colInfoBg)).Children(func() {
							ui.Text(st.T("防休眠已开启", "KeepAwake On")).Style(s.FontSize(11), s.FontWeight(s.Semibold), s.TextColor(colInfoText))
						})
					}
				})
				ui.Dynamic(func() {
					_ = st.Language.Get()
					shortcut := ui.ShortcutText(ui.Cmd, ui.KeyK)
					if shortcut == "" {
						shortcut = "⌘K"
					}
					ui.ButtonBase().Style(
						s.PaddingX(10),
						s.PaddingY(4),
						s.Radius(8),
						s.BorderWidth(1),
						s.BorderStyle(s.Solid),
						s.BorderColor(s.Palette.Border),
						s.Background(colNeutralBg),
						s.Hover(s.Background(s.Palette.SurfaceHover)),
						s.Cursor(s.CursorPointer),
					).OnClick(func() {
						st.CmdPalette.Open.Set(true)
					}).Children(func() {
						ui.Row().Style(s.Align(s.Center), s.Gap(6)).Children(func() {
							ui.Text(st.T("命令面板", "Commands")).Style(s.FontSize(11), s.FontWeight(s.Medium), s.TextColor(s.Palette.TextMuted))
							ui.Text(shortcut).Style(s.Font("monospace"), s.FontSize(10), s.FontWeight(s.Semibold), s.TextColor(s.Palette.Text))
						})
					})
				})
			})

			// Page Host: Queue (virtual ui.List) and Command Config (ui.Split) own full height; other pages scroll cleanly
			ui.Box().Style(s.Grow(1), s.Width(s.Fill), s.MinHeight(0)).Children(func() {
				ui.Dynamic(func() {
					page := st.Page.Get()
					_ = st.Language.Get()
					switch page {
					case "config":
						renderConfigPage(st)
						return
					case "queue", "":
						renderQueuePage(st)
						return
					}
					ui.ScrollView().Style(s.Width(s.Fill), s.Height(s.Fill)).Children(func() {
						ui.Column().Style(s.Width(s.Fill), s.Padding(24), s.Gap(16)).Children(func() {
							switch page {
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
							}
						})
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
