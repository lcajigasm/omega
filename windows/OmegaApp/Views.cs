using Microsoft.UI.Text;
using Microsoft.UI.Xaml;
using Microsoft.UI.Xaml.Controls;
using Microsoft.UI.Xaml.Media;
using Omega.Core;

namespace OmegaApp;

/// <summary>
/// Native WinUI 3 views for all 9 omega screens, talking to omega-gui-bridge.exe via Omega.Core.BridgeClient.
/// </summary>
internal sealed class OmegaViews
{
    private readonly MainWindow _win;
    private readonly Dictionary<string, UIElement> _cache = new();

    // Home
    private readonly TextBlock _homeTitle = new() { FontSize = 28, FontWeight = FontWeights.SemiBold };
    private readonly TextBlock _homeTagline = new() { FontSize = 15, Opacity = 0.75, TextWrapping = TextWrapping.Wrap };
    private readonly TextBlock _homeLastRun = new() { FontSize = 12, Opacity = 0.6 };
    private readonly InfoBar _homeSetupBar = new() { Severity = InfoBarSeverity.Warning, IsClosable = false };
    private readonly StackPanel _homeTasksPanel = new() { Spacing = 10 };
    private readonly TextBox _homeAskBox = new() { PlaceholderText = "Describe what you want omega to do…" };
    private readonly CheckBox _homeDryCheck = new() { Content = "Dry run (make no changes)" };

    // Session
    private readonly StackPanel _sessionLog = new() { Spacing = 10 };
    private readonly ScrollViewer _sessionScroll = new();
    private readonly TextBlock _sessionTitle = new() { FontSize = 16, FontWeight = FontWeights.SemiBold };
    private readonly TextBlock _sessionSub = new() { FontSize = 12, Opacity = 0.7 };
    private readonly ComboBox _sessionMode = new() { Width = 140 };
    private readonly Button _sessionStopBtn = new() { Content = "Stop" };
    private readonly Button _sessionNewBtn = new() { Content = "New Session", Visibility = Visibility.Collapsed };
    private readonly ProgressRing _sessionRing = new() { Width = 16, Height = 16, IsActive = false };
    private readonly TextBlock _sessionStatus = new() { FontSize = 12, Opacity = 0.75 };
    private readonly TextBlock _sessionStats = new() { FontSize = 12, Opacity = 0.75 };
    private readonly TextBox _sessionReplyBox = new() { PlaceholderText = "Reply to omega…", IsEnabled = false };
    private readonly Button _sessionReplyBtn = new() { Content = "Send", IsEnabled = false };
    private bool _updatingMode;

    // History
    private readonly ListView _historyList = new();
    private readonly TextBox _historyOut = new() { IsReadOnly = true, AcceptsReturn = true, TextWrapping = TextWrapping.Wrap, FontFamily = new FontFamily("Cascadia Mono, Consolas") };
    private List<RunInfoDto> _runs = new();

    // Tools
    private readonly ListView _toolsList = new();
    private readonly TextBlock _toolTitle = new() { FontSize = 18, FontWeight = FontWeights.SemiBold };
    private readonly TextBlock _toolCmd = new() { FontSize = 12, Opacity = 0.7, FontFamily = new FontFamily("Cascadia Mono, Consolas") };
    private readonly TextBox _toolArg = new() { Visibility = Visibility.Collapsed };
    private readonly Button _toolRunBtn = new() { Content = "Run", IsEnabled = false };
    private readonly Button _toolStopBtn = new() { Content = "Stop", Visibility = Visibility.Collapsed };
    private readonly TextBox _toolOut = new() { IsReadOnly = true, AcceptsReturn = true, TextWrapping = TextWrapping.Wrap, FontFamily = new FontFamily("Cascadia Mono, Consolas") };
    private List<ToolInfoDto> _tools = new();
    private ToolInfoDto? _selectedTool;

    // Skills, Configure, Agents, System, Settings containers
    private readonly StackPanel _skillsPanel = new() { Spacing = 12 };
    private readonly TextBox _skillInstallBox = new() { PlaceholderText = "owner/repo, git URL, or folder" };
    private readonly StackPanel _cfgPanel = new() { Spacing = 12 };
    private readonly StackPanel _agentsPanel = new() { Spacing = 12 };
    private readonly StackPanel _sysCheckPanel = new() { Spacing = 6 };
    private readonly TextBox _diskFolderBox = new() { PlaceholderText = "Folder (default: Home)" };
    private readonly CheckBox _diskAllCheck = new() { Content = "Include caches and heavy directories" };
    private readonly CheckBox _diskDryCheck = new() { Content = "Dry run" };
    private readonly StackPanel _diskRowsPanel = new() { Spacing = 8 };
    private readonly Button _diskTrashBtn = new() { Content = "Move to Trash (0)", IsEnabled = false };
    private readonly HashSet<string> _diskSelected = new();
    private readonly StackPanel _sysStepsPanel = new() { Spacing = 6 };
    private readonly StackPanel _sysRoutinesPanel = new() { Spacing = 6 };
    private readonly TextBox _sysNotesBox = new() { IsReadOnly = true, AcceptsReturn = true, TextWrapping = TextWrapping.Wrap, MinHeight = 90, FontFamily = new FontFamily("Cascadia Mono, Consolas") };

    // Settings
    private readonly ComboBox _setProvider = new() { MinWidth = 220 };
    private readonly PasswordBox _setKey = new() { PlaceholderText = "API Key", MinWidth = 260 };
    private readonly TextBox _setUrl = new() { PlaceholderText = "Base URL (optional)", MinWidth = 260 };
    private readonly ComboBox _setModel = new() { MinWidth = 240 };
    private readonly TextBox _setCustomModel = new() { PlaceholderText = "Custom model ID", MinWidth = 220 };
    private readonly ComboBox _setLang = new() { MinWidth = 200 };
    private readonly ComboBox _setApproval = new() { MinWidth = 200 };
    private readonly ComboBox _setEffort = new() { MinWidth = 200 };
    private readonly ComboBox _setTimeout = new() { MinWidth = 200 };
    private readonly ToggleSwitch _setCatalog = new() { Header = "Download public model catalog" };
    private readonly TextBlock _setConfigPath = new() { IsTextSelectionEnabled = true, FontFamily = new FontFamily("Cascadia Mono, Consolas"), FontSize = 12 };
    private List<ProviderStatusDto> _providers = new();
    private List<ModelChoiceDto> _models = new();
    private bool _updatingSettings;

    public OmegaViews(MainWindow win)
    {
        _win = win;
    }

    public UIElement GetView(string tag)
    {
        if (_cache.TryGetValue(tag, out var existing)) return existing;
        UIElement v = tag switch
        {
            "home" => BuildHome(),
            "session" => BuildSession(),
            "history" => BuildHistory(),
            "tools" => BuildTools(),
            "skills" => BuildSkills(),
            "configure" => BuildConfigure(),
            "agents" => BuildAgents(),
            "system" => BuildSystem(),
            "settings" => BuildSettings(),
            _ => BuildHome(),
        };
        _cache[tag] = v;
        return v;
    }

    public async Task LoadViewAsync(string tag)
    {
        switch (tag)
        {
            case "history": await LoadHistoryAsync(); break;
            case "tools": await LoadToolsAsync(); break;
            case "skills": await LoadSkillsAsync(); break;
            case "configure": await LoadConfigureAsync(); break;
            case "agents": await LoadAgentsAsync(); break;
            case "system": await LoadSystemAsync(); break;
            case "settings": await LoadSettingsAsync(); break;
        }
    }

    private UIElement BuildHome()
    {
        var root = new StackPanel { Spacing = 18, Padding = new Thickness(28), MaxWidth = 920, HorizontalAlignment = HorizontalAlignment.Left };
        _homeSetupBar.Title = "Setup required";
        _homeSetupBar.Message = "Configure an AI provider to start.";
        var openSet = new Button { Content = "Open Settings" };
        openSet.Click += (_, _) => _win.NavigateTo("settings");
        _homeSetupBar.ActionButton = openSet;

        root.Children.Add(_homeSetupBar);
        root.Children.Add(_homeTitle);
        root.Children.Add(_homeTagline);
        root.Children.Add(_homeLastRun);
        root.Children.Add(_homeTasksPanel);

        var askRow = new Grid { ColumnSpacing = 8 };
        askRow.ColumnDefinitions.Add(new ColumnDefinition { Width = new GridLength(1, GridUnitType.Star) });
        askRow.ColumnDefinitions.Add(new ColumnDefinition { Width = GridLength.Auto });
        Grid.SetColumn(_homeAskBox, 0);
        var askBtn = new Button { Content = "Send" };
        askBtn.Click += async (_, _) =>
        {
            var txt = _homeAskBox.Text.Trim();
            if (string.IsNullOrEmpty(txt)) return;
            _homeAskBox.Text = "";
            await StartTaskAsync("", txt);
        };
        Grid.SetColumn(askBtn, 1);
        askRow.Children.Add(_homeAskBox);
        askRow.Children.Add(askBtn);
        root.Children.Add(askRow);

        _homeDryCheck.Checked += (_, _) => _win.DryRun = true;
        _homeDryCheck.Unchecked += (_, _) => _win.DryRun = false;
        root.Children.Add(_homeDryCheck);

        return new ScrollViewer { Content = root };
    }

    public void PopulateHome(InfoDto info)
    {
        _homeTitle.Text = _win.T("gui.home.title", "omega");
        _homeTagline.Text = info.Tagline;
        _homeLastRun.Text = string.IsNullOrEmpty(info.LastRun) ? "" : $"{_win.T("gui.home.last_run", "Last run")}: {info.LastRun}";
        _homeSetupBar.IsOpen = !_win.ProviderReady;
        _homeTasksPanel.Children.Clear();

        foreach (var t in info.Tasks)
        {
            var btn = new Button
            {
                HorizontalAlignment = HorizontalAlignment.Stretch,
                HorizontalContentAlignment = HorizontalAlignment.Left,
                Padding = new Thickness(14),
                IsEnabled = _win.ProviderReady && !_win.SessionRunning,
            };
            var sp = new StackPanel { Spacing = 4 };
            sp.Children.Add(new TextBlock { Text = t.Title, FontWeight = FontWeights.SemiBold });
            sp.Children.Add(new TextBlock { Text = t.Detail, FontSize = 12, Opacity = 0.7, TextWrapping = TextWrapping.Wrap });
            btn.Content = sp;
            var taskId = t.Id;
            btn.Click += async (_, _) => await StartTaskAsync(taskId, "");
            _homeTasksPanel.Children.Add(btn);
        }
    }

    private UIElement BuildSession()
    {
        var grid = new Grid();
        grid.RowDefinitions.Add(new RowDefinition { Height = GridLength.Auto });
        grid.RowDefinitions.Add(new RowDefinition { Height = new GridLength(1, GridUnitType.Star) });
        grid.RowDefinitions.Add(new RowDefinition { Height = GridLength.Auto });
        grid.RowDefinitions.Add(new RowDefinition { Height = GridLength.Auto });

        var top = new Grid { Padding = new Thickness(16, 12, 16, 12), ColumnSpacing = 10 };
        top.ColumnDefinitions.Add(new ColumnDefinition { Width = new GridLength(1, GridUnitType.Star) });
        top.ColumnDefinitions.Add(new ColumnDefinition { Width = GridLength.Auto });
        top.ColumnDefinitions.Add(new ColumnDefinition { Width = GridLength.Auto });
        var titles = new StackPanel();
        titles.Children.Add(_sessionTitle);
        titles.Children.Add(_sessionSub);
        Grid.SetColumn(titles, 0);

        _sessionMode.Items.Add("ask");
        _sessionMode.Items.Add("auto");
        _sessionMode.Items.Add("readonly");
        _sessionMode.SelectedIndex = 0;
        _sessionMode.SelectionChanged += async (_, _) =>
        {
            if (_updatingMode || !_win.SessionRunning || _win.Bridge is null) return;
            if (_sessionMode.SelectedItem is string m)
                try { await _win.Bridge.CallAsync<string>("SetMode", m); } catch { }
        };
        Grid.SetColumn(_sessionMode, 1);

        var actBtns = new StackPanel { Orientation = Orientation.Horizontal, Spacing = 8 };
        _sessionStopBtn.Click += async (_, _) => { if (_win.Bridge is not null) await _win.Bridge.CallVoidAsync("Stop"); };
        _sessionNewBtn.Click += (_, _) => { _sessionLog.Children.Clear(); _win.NavigateTo("home"); };
        actBtns.Children.Add(_sessionStopBtn);
        actBtns.Children.Add(_sessionNewBtn);
        Grid.SetColumn(actBtns, 2);

        top.Children.Add(titles);
        top.Children.Add(_sessionMode);
        top.Children.Add(actBtns);
        Grid.SetRow(top, 0);
        grid.Children.Add(top);

        _sessionLog.Padding = new Thickness(16);
        _sessionScroll.Content = _sessionLog;
        Grid.SetRow(_sessionScroll, 1);
        grid.Children.Add(_sessionScroll);

        var statusBar = new Grid { Padding = new Thickness(16, 6, 16, 6), ColumnSpacing = 8 };
        statusBar.ColumnDefinitions.Add(new ColumnDefinition { Width = GridLength.Auto });
        statusBar.ColumnDefinitions.Add(new ColumnDefinition { Width = new GridLength(1, GridUnitType.Star) });
        statusBar.ColumnDefinitions.Add(new ColumnDefinition { Width = GridLength.Auto });
        Grid.SetColumn(_sessionRing, 0);
        Grid.SetColumn(_sessionStatus, 1);
        Grid.SetColumn(_sessionStats, 2);
        statusBar.Children.Add(_sessionRing);
        statusBar.Children.Add(_sessionStatus);
        statusBar.Children.Add(_sessionStats);
        Grid.SetRow(statusBar, 2);
        grid.Children.Add(statusBar);

        var replyBar = new Grid { Padding = new Thickness(16, 10, 16, 12), ColumnSpacing = 8 };
        replyBar.ColumnDefinitions.Add(new ColumnDefinition { Width = new GridLength(1, GridUnitType.Star) });
        replyBar.ColumnDefinitions.Add(new ColumnDefinition { Width = GridLength.Auto });
        _sessionReplyBtn.Click += async (_, _) =>
        {
            var t = _sessionReplyBox.Text.Trim();
            if (string.IsNullOrEmpty(t) || _win.Bridge is null) return;
            _sessionReplyBox.Text = "";
            try { await _win.Bridge.CallVoidAsync("Send", t); }
            catch (Exception ex) { _win.ShowBanner(ex.Message, InfoBarSeverity.Error); }
        };
        Grid.SetColumn(_sessionReplyBox, 0);
        Grid.SetColumn(_sessionReplyBtn, 1);
        replyBar.Children.Add(_sessionReplyBox);
        replyBar.Children.Add(_sessionReplyBtn);
        Grid.SetRow(replyBar, 3);
        grid.Children.Add(replyBar);

        return grid;
    }

    private async Task StartTaskAsync(string task, string prompt)
    {
        if (_win.Bridge is null || _win.SessionRunning || !_win.ProviderReady) return;
        _ = GetView("session");
        _sessionLog.Children.Clear();
        _win.SetSessionBadge(true);
        _sessionRing.IsActive = true;
        _sessionStatus.Text = "Working…";
        _sessionStats.Text = "";
        _sessionStopBtn.Visibility = Visibility.Visible;
        _sessionNewBtn.Visibility = Visibility.Collapsed;
        _sessionReplyBox.IsEnabled = true;
        _sessionReplyBtn.IsEnabled = true;
        _win.NavigateTo("session");

        try
        {
            var info = await _win.Bridge.CallAsync<SessionInfoDto>("Start", task, prompt, _win.DryRun);
            if (info is not null)
            {
                _sessionTitle.Text = string.IsNullOrEmpty(info.Task) ? "Session" : info.Task;
                _sessionSub.Text = string.Join(" · ", new[] { info.Provider, info.Model, info.Mode }.Where(s => !string.IsNullOrEmpty(s)));
                _updatingMode = true;
                _sessionMode.SelectedItem = info.Mode ?? "ask";
                _updatingMode = false;
            }
        }
        catch (Exception ex)
        {
            _win.SetSessionBadge(false);
            _sessionRing.IsActive = false;
            _win.ShowBanner(ex.Message, InfoBarSeverity.Error);
        }
    }

    public void HandleSessionEvent(SessionMessageDto msg)
    {
        if (msg.Stats is not null)
            _sessionStats.Text = Formatters.FormatStats(msg.Stats);

        switch (msg.Kind)
        {
            case "closed":
            case "done":
                _win.SetSessionBadge(false);
                _sessionRing.IsActive = false;
                _sessionStatus.Text = "Done";
                _sessionStopBtn.Visibility = Visibility.Collapsed;
                _sessionNewBtn.Visibility = Visibility.Visible;
                _sessionReplyBox.IsEnabled = false;
                _sessionReplyBtn.IsEnabled = false;
                _ = _win.RefreshMonitorAsync();
                return;
            case "idle":
                _sessionRing.IsActive = false;
                _sessionStatus.Text = "Waiting for your reply";
                return;
            case "usage":
            case "mode":
            case "model":
            case "answered":
            case "quit_ask":
                return;
        }

        if (msg.Kind is "assistant" or "thinking" or "error" or "denied")
        {
            var tb = new TextBlock
            {
                Text = string.IsNullOrEmpty(msg.Text) ? (msg.Reason ?? msg.Kind) : msg.Text,
                TextWrapping = TextWrapping.Wrap,
                IsTextSelectionEnabled = true,
            };
            _sessionLog.Children.Add(tb);
        }
        else if (msg.Kind is "tool_start" or "tool_end" or "output")
        {
            var exp = new Expander
            {
                Header = $"{msg.Tool} {msg.Command} {msg.Arg}".Trim(),
                HorizontalAlignment = HorizontalAlignment.Stretch,
                HorizontalContentAlignment = HorizontalAlignment.Left,
                IsExpanded = !string.IsNullOrEmpty(msg.Text),
                Content = new TextBlock
                {
                    Text = msg.Text ?? "",
                    FontFamily = new FontFamily("Cascadia Mono, Consolas"),
                    FontSize = 12,
                    TextWrapping = TextWrapping.Wrap,
                    IsTextSelectionEnabled = true,
                },
            };
            _sessionLog.Children.Add(exp);
        }
        else if (msg.Kind == "confirm")
        {
            var id = msg.Id ?? 0;
            var card = new StackPanel { Spacing = 8, Padding = new Thickness(12) };
            card.Children.Add(new TextBlock { Text = msg.Command ?? msg.Reason ?? msg.Text ?? "Confirm", FontFamily = new FontFamily("Cascadia Mono, Consolas"), TextWrapping = TextWrapping.Wrap });
            var btns = new StackPanel { Orientation = Orientation.Horizontal, Spacing = 8 };
            var created = new List<Button>();
            void AddBtn(string label, string dec)
            {
                var b = new Button { Content = label };
                b.Click += async (_, _) =>
                {
                    foreach (var x in created) x.IsEnabled = false;
                    if (_win.Bridge is not null) await _win.Bridge.CallVoidAsync("Confirm", id, dec);
                };
                created.Add(b);
                btns.Children.Add(b);
            }
            AddBtn("Approve", "approve");
            if (msg.Always != true) AddBtn("Approve all", "all");
            AddBtn("Deny", "deny");
            card.Children.Add(btns);
            _sessionLog.Children.Add(card);
            _win.NavigateTo("session");
        }
        else if (msg.Kind == "password")
        {
            var id = msg.Id ?? 0;
            var card = new StackPanel { Spacing = 8, Padding = new Thickness(12) };
            card.Children.Add(new TextBlock { Text = msg.Text ?? "Administrator password" });
            var pw = new PasswordBox();
            var btns = new StackPanel { Orientation = Orientation.Horizontal, Spacing = 8 };
            var ok = new Button { Content = "Submit" };
            var sk = new Button { Content = "Skip" };
            ok.Click += async (_, _) =>
            {
                pw.IsEnabled = false;
                ok.IsEnabled = false;
                sk.IsEnabled = false;
                var sec = pw.Password;
                pw.Password = "";
                if (_win.Bridge is not null) await _win.Bridge.CallVoidAsync("Password", id, sec);
            };
            sk.Click += async (_, _) =>
            {
                pw.IsEnabled = false;
                ok.IsEnabled = false;
                sk.IsEnabled = false;
                if (_win.Bridge is not null) await _win.Bridge.CallVoidAsync("Password", id, "");
            };
            btns.Children.Add(ok);
            btns.Children.Add(sk);
            card.Children.Add(pw);
            card.Children.Add(btns);
            _sessionLog.Children.Add(card);
            _win.NavigateTo("session");
        }
        _sessionScroll.ChangeView(null, _sessionScroll.ScrollableHeight, null);
    }

    private UIElement BuildHistory()
    {
        var grid = new Grid { ColumnSpacing = 12, Padding = new Thickness(16) };
        grid.ColumnDefinitions.Add(new ColumnDefinition { Width = new GridLength(280) });
        grid.ColumnDefinitions.Add(new ColumnDefinition { Width = new GridLength(1, GridUnitType.Star) });
        _historyList.SelectionChanged += async (_, _) =>
        {
            if (_historyList.SelectedIndex < 0 || _historyList.SelectedIndex >= _runs.Count || _win.Bridge is null) return;
            var r = _runs[_historyList.SelectedIndex];
            try { _historyOut.Text = await _win.Bridge.CallAsync<string>("RunText", r.Name) ?? ""; }
            catch (Exception ex) { _win.ShowBanner(ex.Message, InfoBarSeverity.Error); }
        };
        Grid.SetColumn(_historyList, 0);
        Grid.SetColumn(_historyOut, 1);
        grid.Children.Add(_historyList);
        grid.Children.Add(_historyOut);
        return grid;
    }

    private async Task LoadHistoryAsync()
    {
        if (_win.Bridge is null) return;
        try
        {
            _runs = await _win.Bridge.CallAsync<List<RunInfoDto>>("Runs") ?? new();
            _historyList.Items.Clear();
            foreach (var r in _runs)
                _historyList.Items.Add(string.IsNullOrEmpty(r.Title) ? r.Name : $"{r.Title} ({r.Ago ?? r.Time})");
        }
        catch { }
    }

    private UIElement BuildTools()
    {
        var grid = new Grid { ColumnSpacing = 12, Padding = new Thickness(16) };
        grid.ColumnDefinitions.Add(new ColumnDefinition { Width = new GridLength(260) });
        grid.ColumnDefinitions.Add(new ColumnDefinition { Width = new GridLength(1, GridUnitType.Star) });

        _toolsList.SelectionChanged += (_, _) =>
        {
            if (_toolsList.SelectedIndex < 0 || _toolsList.SelectedIndex >= _tools.Count) return;
            _selectedTool = _tools[_toolsList.SelectedIndex];
            _toolTitle.Text = _selectedTool.Title ?? _selectedTool.Id;
            _toolCmd.Text = _selectedTool.Command ?? "";
            bool hasArg = !string.IsNullOrEmpty(_selectedTool.Arg);
            _toolArg.Visibility = hasArg ? Visibility.Visible : Visibility.Collapsed;
            _toolArg.PlaceholderText = _selectedTool.Arg ?? "";
            _toolArg.Text = _selectedTool.DefaultArg ?? "";
            _toolRunBtn.IsEnabled = true;
        };

        var right = new Grid { RowSpacing = 10 };
        right.RowDefinitions.Add(new RowDefinition { Height = GridLength.Auto });
        right.RowDefinitions.Add(new RowDefinition { Height = new GridLength(1, GridUnitType.Star) });

        var hdr = new StackPanel { Spacing = 8 };
        hdr.Children.Add(_toolTitle);
        hdr.Children.Add(_toolCmd);
        var act = new StackPanel { Orientation = Orientation.Horizontal, Spacing = 8 };
        _toolRunBtn.Click += async (_, _) =>
        {
            if (_selectedTool is null || _win.Bridge is null) return;
            _toolRunBtn.Visibility = Visibility.Collapsed;
            _toolStopBtn.Visibility = Visibility.Visible;
            try { _toolOut.Text = await _win.Bridge.CallAsync<string>("RunTool", _selectedTool.Id, _toolArg.Text) ?? ""; }
            catch (Exception ex) { _toolOut.Text = ex.Message; }
            finally { _toolRunBtn.Visibility = Visibility.Visible; _toolStopBtn.Visibility = Visibility.Collapsed; }
        };
        _toolStopBtn.Click += async (_, _) => { if (_win.Bridge is not null) await _win.Bridge.CallVoidAsync("StopTool"); };
        var copyBtn = new Button { Content = "Copy" };
        copyBtn.Click += (_, _) => _win.CopyToClipboard(_toolOut.Text);
        act.Children.Add(_toolArg);
        act.Children.Add(_toolRunBtn);
        act.Children.Add(_toolStopBtn);
        act.Children.Add(copyBtn);
        hdr.Children.Add(act);

        Grid.SetRow(hdr, 0);
        Grid.SetRow(_toolOut, 1);
        right.Children.Add(hdr);
        right.Children.Add(_toolOut);

        Grid.SetColumn(_toolsList, 0);
        Grid.SetColumn(right, 1);
        grid.Children.Add(_toolsList);
        grid.Children.Add(right);
        return grid;
    }

    private async Task LoadToolsAsync()
    {
        if (_win.Bridge is null) return;
        try
        {
            _tools = await _win.Bridge.CallAsync<List<ToolInfoDto>>("Tools") ?? new();
            _toolsList.Items.Clear();
            foreach (var t in _tools) _toolsList.Items.Add(t.Title ?? t.Id);
        }
        catch { }
    }

    private UIElement BuildSkills()
    {
        var root = new StackPanel { Spacing = 14, Padding = new Thickness(24) };
        var bar = new StackPanel { Orientation = Orientation.Horizontal, Spacing = 8 };
        _skillInstallBox.Width = 300;
        var inst = new Button { Content = "Install" };
        inst.Click += async (_, _) =>
        {
            if (_win.Bridge is null || string.IsNullOrWhiteSpace(_skillInstallBox.Text)) return;
            var src = _skillInstallBox.Text.Trim();
            _skillInstallBox.Text = "";
            try { await _win.Bridge.CallAsync<string>("SkillAction", "install", "", src); await LoadSkillsAsync(); }
            catch (Exception ex) { _win.ShowBanner(ex.Message, InfoBarSeverity.Error); }
        };
        var syncAll = new Button { Content = "Sync all" };
        syncAll.Click += async (_, _) => { if (_win.Bridge is not null) { await _win.Bridge.CallAsync<string>("SkillAction", "sync", "", ""); await LoadSkillsAsync(); } };
        var updAll = new Button { Content = "Update all" };
        updAll.Click += async (_, _) => { if (_win.Bridge is not null) { await _win.Bridge.CallAsync<string>("SkillAction", "update", "", ""); await LoadSkillsAsync(); } };
        bar.Children.Add(_skillInstallBox);
        bar.Children.Add(inst);
        bar.Children.Add(syncAll);
        bar.Children.Add(updAll);
        root.Children.Add(bar);
        root.Children.Add(_skillsPanel);
        return new ScrollViewer { Content = root };
    }

    private async Task LoadSkillsAsync()
    {
        if (_win.Bridge is null) return;
        try
        {
            var v = await _win.Bridge.CallAsync<SkillsViewDto>("Skills");
            _skillsPanel.Children.Clear();
            if (v is null) return;
            foreach (var s in v.Skills)
            {
                var row = new StackPanel { Orientation = Orientation.Horizontal, Spacing = 10 };
                row.Children.Add(new TextBlock { Text = s.Name, FontWeight = FontWeights.SemiBold, VerticalAlignment = VerticalAlignment.Center });
                var upd = new Button { Content = "Update" };
                var name = s.Name;
                upd.Click += async (_, _) => { await _win.Bridge.CallAsync<string>("SkillAction", "update", name, ""); await LoadSkillsAsync(); };
                var rem = new Button { Content = "Remove" };
                rem.Click += async (_, _) => { await _win.Bridge.CallAsync<string>("SkillAction", "remove", name, ""); await LoadSkillsAsync(); };
                row.Children.Add(upd);
                row.Children.Add(rem);
                _skillsPanel.Children.Add(row);
            }
        }
        catch { }
    }

    private UIElement BuildConfigure()
    {
        var root = new StackPanel { Spacing = 14, Padding = new Thickness(24) };
        var bar = new StackPanel { Orientation = Orientation.Horizontal, Spacing = 8 };
        var allBtn = new Button { Content = "Apply all" };
        allBtn.Click += async (_, _) => { if (_win.Bridge is not null) { await _win.Bridge.CallAsync<string>("ConfigureApply", "all", ""); await LoadConfigureAsync(); } };
        var enfBtn = new Button { Content = "Enforce budgets" };
        enfBtn.Click += async (_, _) => { if (_win.Bridge is not null) { await _win.Bridge.CallAsync<string>("ConfigureEnforce"); await LoadConfigureAsync(); } };
        bar.Children.Add(allBtn);
        bar.Children.Add(enfBtn);
        root.Children.Add(bar);
        root.Children.Add(_cfgPanel);
        return new ScrollViewer { Content = root };
    }

    private async Task LoadConfigureAsync()
    {
        if (_win.Bridge is null) return;
        try
        {
            var cfg = await _win.Bridge.CallAsync<ConfigureReportDto>("Configure");
            _cfgPanel.Children.Clear();
            if (cfg is null) return;
            int pending = cfg.Disk.Count(c => !c.Ok) + cfg.Tools.Where(t => t.Installed).Sum(t => t.Pending ?? 0);
            _win.SetConfigureBadge(pending);

            foreach (var c in cfg.Disk)
                _cfgPanel.Children.Add(MakeConfigureRow(c));

            foreach (var t in cfg.Tools.Where(x => x.Installed))
            {
                var sp = new StackPanel { Spacing = 8 };
                foreach (var c in t.Checks ?? new()) sp.Children.Add(MakeConfigureRow(c));
                _cfgPanel.Children.Add(new Expander { Header = $"{t.Name} ({t.Pending ?? 0} pending)", Content = sp, HorizontalAlignment = HorizontalAlignment.Stretch });
            }
        }
        catch { }
    }

    private UIElement MakeConfigureRow(ConfigureCheckDto c)
    {
        var row = new StackPanel { Spacing = 4 };
        row.Children.Add(new TextBlock { Text = $"{(c.Ok ? "✓" : "⚠")} {c.Title}", FontWeight = FontWeights.SemiBold });
        row.Children.Add(new TextBlock { Text = $"Now: {c.Current ?? "—"} · Recommended: {c.Recommended ?? "—"}", FontSize = 12, Opacity = 0.75 });
        if (!c.Ok && string.IsNullOrEmpty(c.Blocked))
        {
            var b = new Button { Content = "Apply" };
            var id = c.Id;
            b.Click += async (_, _) => { if (_win.Bridge is not null) { await _win.Bridge.CallAsync<string>("ConfigureApply", id, ""); await LoadConfigureAsync(); } };
            row.Children.Add(b);
        }
        return row;
    }

    private UIElement BuildAgents()
    {
        var root = new StackPanel { Spacing = 14, Padding = new Thickness(24) };
        var endAll = new Button { Content = "End all leftovers" };
        endAll.Click += async (_, _) => { if (_win.Bridge is not null) { await _win.Bridge.CallAsync<string>("AgentEnd", "all", ""); await LoadAgentsAsync(); } };
        root.Children.Add(endAll);
        root.Children.Add(_agentsPanel);
        return new ScrollViewer { Content = root };
    }

    private async Task LoadAgentsAsync()
    {
        if (_win.Bridge is null) return;
        try
        {
            var ag = await _win.Bridge.CallAsync<AgentsViewDto>("Agents");
            _agentsPanel.Children.Clear();
            if (ag is null) return;
            _win.SetAgentsBadge(ag.Count);
            if (!ag.Supported)
            {
                _agentsPanel.Children.Add(new TextBlock { Text = "Process inspection is not supported on this OS.", Opacity = 0.7 });
                return;
            }
            foreach (var g in ag.Leftovers)
            {
                var sp = new StackPanel { Orientation = Orientation.Horizontal, Spacing = 10 };
                sp.Children.Add(new TextBlock { Text = $"{g.Title ?? g.Agent ?? g.Id} · {g.Memory}", VerticalAlignment = VerticalAlignment.Center });
                var b = new Button { Content = "End" };
                var id = g.Id;
                b.Click += async (_, _) => { await _win.Bridge.CallAsync<string>("AgentEnd", "group", id); await LoadAgentsAsync(); };
                sp.Children.Add(b);
                _agentsPanel.Children.Add(sp);
            }
        }
        catch { }
    }

    private UIElement BuildSystem()
    {
        var root = new StackPanel { Spacing = 18, Padding = new Thickness(24) };

        var checkBtn = new Button { Content = "Run system check" };
        checkBtn.Click += async (_, _) => await LoadCheckAsync();
        root.Children.Add(checkBtn);
        root.Children.Add(_sysCheckPanel);

        root.Children.Add(new TextBlock { Text = "Disk usage scanner", FontSize = 18, FontWeight = FontWeights.SemiBold });
        var dbar = new StackPanel { Orientation = Orientation.Horizontal, Spacing = 8 };
        _diskFolderBox.Width = 320;
        var brw = new Button { Content = "Browse…" };
        brw.Click += async (_, _) => { var p = await _win.PickFolderAsync(); if (!string.IsNullOrEmpty(p)) _diskFolderBox.Text = p; };
        var scn = new Button { Content = "Scan" };
        scn.Click += async (_, _) => await ScanDiskAsync();
        dbar.Children.Add(_diskFolderBox);
        dbar.Children.Add(brw);
        dbar.Children.Add(scn);
        root.Children.Add(dbar);

        var dopts = new StackPanel { Orientation = Orientation.Horizontal, Spacing = 12 };
        _diskTrashBtn.Click += async (_, _) => await TrashDiskAsync();
        dopts.Children.Add(_diskAllCheck);
        dopts.Children.Add(_diskDryCheck);
        dopts.Children.Add(_diskTrashBtn);
        root.Children.Add(dopts);
        root.Children.Add(_diskRowsPanel);

        root.Children.Add(new TextBlock { Text = "Routines", FontSize = 18, FontWeight = FontWeights.SemiBold });
        root.Children.Add(_sysRoutinesPanel);

        root.Children.Add(new TextBlock { Text = "Maintenance steps", FontSize = 18, FontWeight = FontWeights.SemiBold });
        root.Children.Add(_sysStepsPanel);

        var notesHdr = new StackPanel { Orientation = Orientation.Horizontal, Spacing = 12 };
        notesHdr.Children.Add(new TextBlock { Text = "Notes", FontSize = 18, FontWeight = FontWeights.SemiBold });
        var clrNotes = new Button { Content = "Clear notes" };
        clrNotes.Click += async (_, _) => { if (_win.Bridge is not null) { await _win.Bridge.CallVoidAsync("ClearNotes"); _sysNotesBox.Text = ""; } };
        notesHdr.Children.Add(clrNotes);
        root.Children.Add(notesHdr);
        root.Children.Add(_sysNotesBox);

        return new ScrollViewer { Content = root };
    }

    private async Task LoadSystemAsync()
    {
        await LoadCheckAsync();
        if (_win.Bridge is null) return;
        try
        {
            var steps = await _win.Bridge.CallAsync<List<StepInfoDto>>("Steps") ?? new();
            _sysStepsPanel.Children.Clear();
            foreach (var s in steps)
            {
                var sw = new ToggleSwitch { Header = $"{s.Name} ({s.Category} · {s.Risk})", IsOn = !s.Skipped };
                var id = s.Id;
                sw.Toggled += async (_, _) => { if (_win.Bridge is not null) await _win.Bridge.CallVoidAsync("SkipStep", id, !sw.IsOn); };
                _sysStepsPanel.Children.Add(sw);
            }
            var routines = await _win.Bridge.CallAsync<RoutinesInfoDto>("Routines");
            _sysRoutinesPanel.Children.Clear();
            if (routines?.Routines is not null)
            {
                foreach (var r in routines.Routines)
                    _sysRoutinesPanel.Children.Add(new TextBlock { Text = $"{r.Name} — {r.Steps.Count} steps ({r.Options ?? "every day"})" });
            }
            _sysNotesBox.Text = await _win.Bridge.CallAsync<string>("Notes") ?? "";
        }
        catch { }
    }

    private async Task LoadCheckAsync()
    {
        if (_win.Bridge is null) return;
        try
        {
            var chk = await _win.Bridge.CallAsync<CheckReportDto>("Check");
            _sysCheckPanel.Children.Clear();
            if (chk is null) return;
            _sysCheckPanel.Children.Add(new TextBlock { Text = chk.Ok ? "✓ Healthy" : "⚠ Issues found", FontWeight = FontWeights.SemiBold });
            foreach (var l in chk.Lines)
                _sysCheckPanel.Children.Add(new TextBlock { Text = l, FontFamily = new FontFamily("Cascadia Mono, Consolas"), FontSize = 12 });
        }
        catch { }
    }

    private async Task ScanDiskAsync()
    {
        if (_win.Bridge is null) return;
        try
        {
            var r = await _win.Bridge.CallAsync<DiskTreeReportDto>("DiskTree", _diskFolderBox.Text, 2, 40, _diskAllCheck.IsChecked == true);
            _diskRowsPanel.Children.Clear();
            _diskSelected.Clear();
            _diskTrashBtn.Content = "Move to Trash (0)";
            _diskTrashBtn.IsEnabled = false;
            var entries = r?.Entries ?? new();
            long maxSz = Math.Max(1, entries.Select(e => e.Size).DefaultIfEmpty(1).Max());
            foreach (var e in entries)
            {
                var row = new StackPanel { Spacing = 3 };
                var top = new StackPanel { Orientation = Orientation.Horizontal, Spacing = 8 };
                if (e.Trashable)
                {
                    var chk = new CheckBox { Content = $"{e.Name} ({Formatters.FormatBytes(e.Size)})" };
                    var path = e.Path;
                    chk.Checked += (_, _) => { _diskSelected.Add(path); _diskTrashBtn.Content = $"Move to Trash ({_diskSelected.Count})"; _diskTrashBtn.IsEnabled = true; };
                    chk.Unchecked += (_, _) => { _diskSelected.Remove(path); _diskTrashBtn.Content = $"Move to Trash ({_diskSelected.Count})"; _diskTrashBtn.IsEnabled = _diskSelected.Count > 0; };
                    top.Children.Add(chk);
                }
                else
                {
                    top.Children.Add(new TextBlock { Text = $"🔒 {e.Name} ({Formatters.FormatBytes(e.Size)})" });
                }
                row.Children.Add(top);
                row.Children.Add(new ProgressBar { Maximum = 1, Value = (double)e.Size / maxSz });
                _diskRowsPanel.Children.Add(row);
            }
        }
        catch (Exception ex) { _win.ShowBanner(ex.Message, InfoBarSeverity.Error); }
    }

    private async Task TrashDiskAsync()
    {
        if (_win.Bridge is null || _diskSelected.Count == 0) return;
        try
        {
            await _win.Bridge.CallAsync<List<DiskTreeMoveResultDto>>("DiskTreeTrash", _diskSelected.ToArray(), _diskDryCheck.IsChecked == true);
            _win.ShowBanner("Trash operation complete", InfoBarSeverity.Success);
            if (_diskDryCheck.IsChecked != true)
            {
                await ScanDiskAsync();
                await _win.RefreshMonitorAsync();
            }
        }
        catch (Exception ex) { _win.ShowBanner(ex.Message, InfoBarSeverity.Error); }
    }

    private UIElement BuildSettings()
    {
        var root = new StackPanel { Spacing = 14, Padding = new Thickness(24), MaxWidth = 640, HorizontalAlignment = HorizontalAlignment.Left };
        root.Children.Add(new TextBlock { Text = "AI Provider", FontSize = 18, FontWeight = FontWeights.SemiBold });
        root.Children.Add(_setProvider);
        root.Children.Add(_setKey);
        root.Children.Add(_setUrl);
        var saveProv = new Button { Content = "Save provider" };
        saveProv.Click += async (_, _) =>
        {
            if (_win.Bridge is null || _setProvider.SelectedIndex < 0 || _setProvider.SelectedIndex >= _providers.Count) return;
            var p = _providers[_setProvider.SelectedIndex];
            try
            {
                await _win.Bridge.CallAsync<SetupResultDto>("SaveSetup", p.Name, _setKey.Password, _setUrl.Text);
                _setKey.Password = "";
                _win.ShowBanner("Provider saved", InfoBarSeverity.Success);
                await _win.RefreshInfoAsync();
                await LoadSettingsAsync();
            }
            catch (Exception ex) { _win.ShowBanner(ex.Message, InfoBarSeverity.Error); }
        };
        root.Children.Add(saveProv);

        root.Children.Add(new TextBlock { Text = "Model", FontSize = 18, FontWeight = FontWeights.SemiBold });
        _setModel.SelectionChanged += async (_, _) =>
        {
            if (_updatingSettings || _win.Bridge is null || _setModel.SelectedIndex < 0 || _setModel.SelectedIndex >= _models.Count) return;
            await _win.Bridge.CallVoidAsync("SetModel", _models[_setModel.SelectedIndex].Id);
            _win.ShowBanner("Model updated", InfoBarSeverity.Success);
        };
        root.Children.Add(_setModel);
        var custRow = new StackPanel { Orientation = Orientation.Horizontal, Spacing = 8 };
        var custApply = new Button { Content = "Apply" };
        custApply.Click += async (_, _) =>
        {
            if (_win.Bridge is null || string.IsNullOrWhiteSpace(_setCustomModel.Text)) return;
            await _win.Bridge.CallVoidAsync("SetModel", _setCustomModel.Text.Trim());
            _win.ShowBanner("Model updated", InfoBarSeverity.Success);
        };
        custRow.Children.Add(_setCustomModel);
        custRow.Children.Add(custApply);
        root.Children.Add(custRow);

        root.Children.Add(new TextBlock { Text = "General", FontSize = 18, FontWeight = FontWeights.SemiBold });
        foreach (var a in new[] { "dangerous", "all", "never" }) _setApproval.Items.Add(a);
        foreach (var e in new[] { "", "low", "medium", "high", "xhigh", "max" }) _setEffort.Items.Add(string.IsNullOrEmpty(e) ? "default" : e);
        foreach (var t in new[] { "30s", "1m", "2m", "5m", "10m", "15m" }) _setTimeout.Items.Add(t);

        _setApproval.SelectionChanged += async (_, _) =>
        {
            if (_updatingSettings || _win.Bridge is null || _setApproval.SelectedItem is not string v) return;
            await _win.Bridge.CallVoidAsync("SetSetting", "approval", v);
        };
        _setEffort.SelectionChanged += async (_, _) =>
        {
            if (_updatingSettings || _win.Bridge is null || _setEffort.SelectedItem is not string v) return;
            await _win.Bridge.CallVoidAsync("SetSetting", "effort", v == "default" ? "" : v);
        };
        _setTimeout.SelectionChanged += async (_, _) =>
        {
            if (_updatingSettings || _win.Bridge is null || _setTimeout.SelectedItem is not string v) return;
            await _win.Bridge.CallVoidAsync("SetSetting", "command_timeout", v);
        };
        _setCatalog.Toggled += async (_, _) =>
        {
            if (_updatingSettings || _win.Bridge is null) return;
            await _win.Bridge.CallVoidAsync("SetSetting", "model_catalog", _setCatalog.IsOn ? "live" : "off");
        };

        root.Children.Add(new TextBlock { Text = "Approval" });
        root.Children.Add(_setApproval);
        root.Children.Add(new TextBlock { Text = "Reasoning effort" });
        root.Children.Add(_setEffort);
        root.Children.Add(new TextBlock { Text = "Command timeout" });
        root.Children.Add(_setTimeout);
        root.Children.Add(_setCatalog);
        root.Children.Add(_setConfigPath);
        return new ScrollViewer { Content = root };
    }

    private async Task LoadSettingsAsync()
    {
        if (_win.Bridge is null) return;
        _updatingSettings = true;
        try
        {
            var s = await _win.Bridge.CallAsync<AppSettingsDto>("Settings");
            _providers = await _win.Bridge.CallAsync<List<ProviderStatusDto>>("Providers") ?? new();
            _models = await _win.Bridge.CallAsync<List<ModelChoiceDto>>("Models") ?? new();

            _setProvider.Items.Clear();
            int curProv = 0;
            for (int i = 0; i < _providers.Count; i++)
            {
                var p = _providers[i];
                _setProvider.Items.Add(p.Label + (p.Current ? " ★" : ""));
                if (p.Current) { curProv = i; _setUrl.Text = p.BaseUrl ?? p.DefaultUrl ?? ""; }
            }
            if (_providers.Count > 0) _setProvider.SelectedIndex = curProv;

            _setModel.Items.Clear();
            foreach (var m in _models) _setModel.Items.Add(m.Label);
            if (s is not null)
            {
                int mi = _models.FindIndex(x => x.Id == s.Model);
                if (mi >= 0) _setModel.SelectedIndex = mi;
                _setApproval.SelectedItem = s.Approval;
                _setEffort.SelectedItem = string.IsNullOrEmpty(s.Effort) ? "default" : s.Effort;
                _setTimeout.SelectedItem = s.Timeout;
                _setCatalog.IsOn = s.Catalog;
                _setConfigPath.Text = $"Config: {s.Path}";
            }
        }
        catch { }
        finally { _updatingSettings = false; }
    }
}
