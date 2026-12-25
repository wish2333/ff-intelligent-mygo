package uiapp

import (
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
			Width:  1180,
			Height: 760,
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

func renderShell(st *AppState) {
	ui.Row().Style(s.Width(s.Fill), s.Height(s.Fill)).Children(func() {
		// Left Navigation Sidebar (7 pages matching ff-intelligent-neo)
		ui.Column().Style(
			s.Width(210),
			s.Height(s.Fill),
			s.Padding(14),
			s.Gap(8),
			s.Background(s.Palette.Surface),
		).Children(func() {
			ui.Text("FF Intelligent").Style(s.FontSize(18), s.FontWeight(s.Bold))
			ui.Text("MyGo Native UI").Style(s.FontSize(11))
			ui.Divider()

			ui.Dynamic(func() {
				_ = st.Language.Get()
				ui.Column().Style(s.Width(s.Fill), s.Gap(6)).Children(func() {
					ui.Button(st.T("任务队列", "Task Queue")).Style(s.Width(s.Fill)).OnClick(func() {
						st.Page.Set("queue")
					})
					ui.Button(st.T("命令配置", "Command Config")).Style(s.Width(s.Fill)).OnClick(func() {
						st.Page.Set("config")
					})
					ui.Button(st.T("音视频混流", "Audio & Subtitles")).Style(s.Width(s.Fill)).OnClick(func() {
						st.Page.Set("avsmix")
					})
					ui.Button(st.T("多视频合并", "Video Merge")).Style(s.Width(s.Fill)).OnClick(func() {
						st.Page.Set("merge")
					})
					ui.Button(st.T("自定义命令", "Custom Command")).Style(s.Width(s.Fill)).OnClick(func() {
						st.Page.Set("custom")
					})
					ui.Button(st.T("智能剪辑", "Auto-Cut")).Style(s.Width(s.Fill)).OnClick(func() {
						st.Page.Set("autocut")
					})
					ui.Divider()
					ui.Button(st.T("设置", "Settings")).Style(s.Width(s.Fill)).OnClick(func() {
						st.Page.Set("settings")
					})
				})
			})

			ui.Spacer()
			ui.Divider()
			ui.Text("Agent CLI: ff-intelligent guide --json").Style(s.FontSize(10))
		})

		// Right Main Content Area
		ui.ScrollView().Style(s.Grow(1), s.Height(s.Fill)).Children(func() {
			ui.Column().Style(s.Width(s.Fill), s.Padding(20), s.Gap(12)).Children(func() {
				// Top status / KeepAwake / toast bar
				ui.Row().Style(s.Width(s.Fill), s.Gap(8)).Children(func() {
					ui.Text(st.DoctorSummary).Style(s.Grow(1), s.FontSize(12))
					ui.Dynamic(func() {
						if st.KeepAwakeActive.Get() {
							ui.Badge(st.T("防休眠已开启", "KeepAwake On"))
						}
					})
					ui.Text(st.ToastMsg).Style(s.FontSize(12), s.FontWeight(s.Semibold))
				})
				ui.Divider()

				// Routed 7-page view (rebuilds on Page or Language switch)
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
}
