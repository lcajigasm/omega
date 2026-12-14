using Microsoft.UI.Xaml;

namespace OmegaApp;

public partial class App : Application
{
    private MainWindow? _window;

    public App()
    {
        InitializeComponent();
    }

    protected override void OnLaunched(LaunchActivatedEventArgs args)
    {
        var cliArgs = Environment.GetCommandLineArgs();
        bool demo = cliArgs.Contains("--demo", StringComparer.OrdinalIgnoreCase)
            || Environment.GetEnvironmentVariable("OMEGA_DEMO") == "1";
        _window = new MainWindow(demo);
        _window.Activate();
    }
}
