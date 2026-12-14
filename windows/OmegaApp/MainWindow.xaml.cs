using System.Text.Json;
using Microsoft.UI;
using Microsoft.UI.Windowing;
using Microsoft.UI.Xaml;
using Microsoft.UI.Xaml.Controls;
using Microsoft.UI.Xaml.Media;
using Omega.Core;
using Windows.ApplicationModel.DataTransfer;
using Windows.Storage.Pickers;
using WinRT.Interop;

namespace OmegaApp;

public sealed partial class MainWindow : Window
{
    private readonly bool _demo;
    private readonly DispatcherTimer _monitorTimer = new();
    private bool _quitting;

    internal BridgeClient? Bridge { get; private set; }
    internal InfoDto? CurrentInfo { get; private set; }
    internal bool ProviderReady => (CurrentInfo?.Ready ?? false) || (CurrentInfo?.Demo ?? false);
    internal bool SessionRunning { get; set; }
    internal bool DryRun { get; set; }
    internal string CurrentTag { get; private set; } = "home";

    private readonly OmegaViews _views;

    public MainWindow(bool demo)
    {
        _demo = demo;
        InitializeComponent();

        // Native Windows 11 Mica material & integrated title bar
        SystemBackdrop = new MicaBackdrop();
        ExtendsContentIntoTitleBar = true;
        SetTitleBar(AppTitleBar);

        var hwnd = WindowNative.GetWindowHandle(this);
        var winId = Win32Interop.GetWindowIdFromWindow(hwnd);
        var appWindow = AppWindow.GetFromWindowId(winId);
        appWindow.Resize(new Windows.Graphics.SizeInt32(1080, 740));
        appWindow.Closing += AppWindow_Closing;

        _views = new OmegaViews(this);

        StartBridge();
        NavView.SelectedItem = NavHome;
        NavigateTo("home");

        _monitorTimer.Interval = TimeSpan.FromSeconds(60);
        _monitorTimer.Tick += async (_, _) => await RefreshMonitorAsync();
        _monitorTimer.Start();
    }

    private void StartBridge()
    {
        try
        {
            var path = Formatters.ResolveBridgePath();
            Bridge = BridgeClient.Start(path, _demo);
            Bridge.EventReceived += (name, data) =>
            {
                if (name != "omega") return;
                DispatcherQueue.TryEnqueue(() =>
                {
                    try
                    {
                        var msg = data.Deserialize<SessionMessageDto>();
                        if (msg is not null) _views.HandleSessionEvent(msg);
                    }
                    catch { }
                });
            };
            _ = InitializeAsync();
        }
        catch (Exception ex)
        {
            ShowBanner(ex.Message, InfoBarSeverity.Error);
        }
    }

    private async Task InitializeAsync()
    {
        await RefreshInfoAsync();
        await RefreshMonitorAsync();
        await RefreshBadgesAsync();
    }

    internal string T(string key, string fallback)
    {
        if (CurrentInfo?.Text is not null && CurrentInfo.Text.TryGetValue(key, out var v) && !string.IsNullOrEmpty(v))
            return v;
        return fallback;
    }

    internal void ShowBanner(string message, InfoBarSeverity severity = InfoBarSeverity.Informational)
    {
        BannerInfoBar.Severity = severity;
        BannerInfoBar.Message = message;
        BannerInfoBar.IsOpen = true;
    }

    internal void CopyToClipboard(string text)
    {
        var dp = new DataPackage();
        dp.SetText(text);
        Clipboard.SetContent(dp);
        ShowBanner(T("gui.copied", "Copied to clipboard"), InfoBarSeverity.Success);
    }

    internal async Task<string?> PickFolderAsync()
    {
        var picker = new FolderPicker();
        picker.FileTypeFilter.Add("*");
        var hwnd = WindowNative.GetWindowHandle(this);
        InitializeWithWindow.Initialize(picker, hwnd);
        var folder = await picker.PickSingleFolderAsync();
        return folder?.Path;
    }

    internal void SetSessionBadge(bool running)
    {
        SessionRunning = running;
        SessionBadge.Visibility = running ? Visibility.Visible : Visibility.Collapsed;
    }

    internal void SetConfigureBadge(int count)
    {
        ConfigureBadge.Value = count;
        ConfigureBadge.Visibility = count > 0 ? Visibility.Visible : Visibility.Collapsed;
    }

    internal void SetAgentsBadge(int count)
    {
        AgentsBadge.Value = count;
        AgentsBadge.Visibility = count > 0 ? Visibility.Visible : Visibility.Collapsed;
    }

    internal async Task RefreshInfoAsync()
    {
        if (Bridge is null) return;
        try
        {
            var info = await Bridge.CallAsync<InfoDto>("Info");
            if (info is null) return;
            CurrentInfo = info;
            TitleVersionText.Text = $"v{info.Version}" + (info.Demo ? " · Demo" : "");
            FooterProviderText.Text = string.IsNullOrEmpty(info.Provider) ? "—" : info.Provider;
            _views.PopulateHome(info);
            if (!ProviderReady && CurrentTag == "home")
            {
                NavigateTo("settings");
            }
        }
        catch (Exception ex)
        {
            ShowBanner(ex.Message, InfoBarSeverity.Error);
        }
    }

    internal async Task RefreshMonitorAsync()
    {
        if (Bridge is null) return;
        try
        {
            var m = await Bridge.CallAsync<MonitorDto>("Monitor");
            if (m is not null && m.TotalBytes > 0)
            {
                double used = Math.Clamp(1.0 - ((double)m.FreeBytes / m.TotalBytes), 0, 1);
                FooterDiskBar.Value = used;
                FooterDiskText.Text = $"Disk · {Formatters.FormatBytes((long)m.FreeBytes)} free";
                FooterDiskBar.Visibility = Visibility.Visible;
                FooterDiskText.Visibility = Visibility.Visible;
            }
        }
        catch { }
    }

    internal async Task RefreshBadgesAsync()
    {
        if (Bridge is null) return;
        try
        {
            var cfg = await Bridge.CallAsync<ConfigureReportDto>("Configure");
            if (cfg is not null)
            {
                int p = cfg.Disk.Count(c => !c.Ok) + cfg.Tools.Where(t => t.Installed).Sum(t => t.Pending ?? 0);
                SetConfigureBadge(p);
            }
            var ag = await Bridge.CallAsync<AgentsViewDto>("Agents");
            if (ag is not null) SetAgentsBadge(ag.Count);
        }
        catch { }
    }

    internal void NavigateTo(string tag)
    {
        CurrentTag = tag;
        ViewHost.Content = _views.GetView(tag);
        if (tag == "settings")
        {
            NavView.SelectedItem = NavView.SettingsItem;
        }
        else
        {
            foreach (var item in NavView.MenuItems.OfType<NavigationViewItem>())
            {
                if (Equals(item.Tag, tag))
                {
                    NavView.SelectedItem = item;
                    break;
                }
            }
        }
        _ = _views.LoadViewAsync(tag);
    }

    private void NavView_SelectionChanged(NavigationView sender, NavigationViewSelectionChangedEventArgs args)
    {
        if (args.IsSettingsSelected)
        {
            if (CurrentTag != "settings") NavigateTo("settings");
            return;
        }
        if (args.SelectedItem is NavigationViewItem item && item.Tag is string tag && tag != CurrentTag)
        {
            NavigateTo(tag);
        }
    }

    private async void AppWindow_Closing(AppWindow sender, AppWindowClosingEventArgs args)
    {
        if (!SessionRunning || _quitting)
        {
            _monitorTimer.Stop();
            if (Bridge is not null) await Bridge.DisposeAsync();
            return;
        }

        args.Cancel = true;
        var dlg = new ContentDialog
        {
            Title = "Stop running session?",
            Content = T("gui.quit_ask", "A session is currently running. Closing omega will stop it."),
            PrimaryButtonText = "Keep running",
            SecondaryButtonText = "Stop and quit",
            DefaultButton = ContentDialogButton.Primary,
            XamlRoot = Content.XamlRoot,
        };
        var result = await dlg.ShowAsync();
        if (result == ContentDialogResult.Secondary)
        {
            _quitting = true;
            _monitorTimer.Stop();
            if (Bridge is not null)
            {
                try { await Bridge.CallVoidAsync("Shutdown"); } catch { }
                await Bridge.DisposeAsync();
            }
            Close();
        }
    }
}
