using System.Collections.Concurrent;
using System.Diagnostics;
using System.Text;
using System.Text.Json;

namespace Omega.Core;

/// <summary>
/// Async newline-delimited JSON-RPC client for omega-gui-bridge.exe (internal/guirpc).
/// </summary>
public sealed class BridgeClient : IAsyncDisposable
{
    private readonly Process _process;
    private readonly StreamWriter _stdin;
    private readonly SemaphoreSlim _writeLock = new(1, 1);
    private readonly ConcurrentDictionary<int, TaskCompletionSource<JsonElement>> _pending = new();
    private readonly CancellationTokenSource _cts = new();
    private readonly Task _readLoop;
    private int _nextId;

    public event Action<string, JsonElement>? EventReceived;

    private BridgeClient(Process process)
    {
        _process = process;
        _stdin = new StreamWriter(process.StandardInput.BaseStream, new UTF8Encoding(false))
        {
            AutoFlush = true,
            NewLine = "\n",
        };
        _readLoop = Task.Run(ReadLoopAsync);
    }

    public static BridgeClient Start(string bridgePath, bool demo = false)
    {
        var psi = new ProcessStartInfo
        {
            FileName = bridgePath,
            Arguments = demo ? "--demo" : "",
            UseShellExecute = false,
            CreateNoWindow = true,
            RedirectStandardInput = true,
            RedirectStandardOutput = true,
            RedirectStandardError = true,
            StandardOutputEncoding = Encoding.UTF8,
            StandardErrorEncoding = Encoding.UTF8,
        };
        var proc = Process.Start(psi) ?? throw new InvalidOperationException("Could not start omega-gui-bridge");
        return new BridgeClient(proc);
    }

    public async Task<T?> CallAsync<T>(string method, params object?[] args)
    {
        var el = await CallRawAsync(method, args).ConfigureAwait(false);
        if (el.ValueKind == JsonValueKind.Null || el.ValueKind == JsonValueKind.Undefined)
            return default;
        return el.Deserialize<T>();
    }

    public async Task CallVoidAsync(string method, params object?[] args)
    {
        await CallRawAsync(method, args).ConfigureAwait(false);
    }

    public async Task<JsonElement> CallRawAsync(string method, params object?[] args)
    {
        int id = Interlocked.Increment(ref _nextId);
        var tcs = new TaskCompletionSource<JsonElement>(TaskCreationOptions.RunContinuationsAsynchronously);
        _pending[id] = tcs;

        var payload = JsonSerializer.Serialize(new
        {
            kind = "req",
            id,
            method,
            @params = args,
        });

        await _writeLock.WaitAsync(_cts.Token).ConfigureAwait(false);
        try
        {
            await _stdin.WriteLineAsync(payload).ConfigureAwait(false);
        }
        catch (Exception ex)
        {
            _pending.TryRemove(id, out _);
            tcs.TrySetException(ex);
            throw;
        }
        finally
        {
            _writeLock.Release();
        }

        return await tcs.Task.ConfigureAwait(false);
    }

    private async Task ReadLoopAsync()
    {
        try
        {
            using var reader = _process.StandardOutput;
            while (!_cts.IsCancellationRequested)
            {
                var line = await reader.ReadLineAsync().ConfigureAwait(false);
                if (line is null) break;
                if (string.IsNullOrWhiteSpace(line)) continue;
                HandleLine(line);
            }
        }
        catch
        {
            // Process exited or stream closed.
        }
        finally
        {
            foreach (var kv in _pending)
            {
                if (_pending.TryRemove(kv.Key, out var tcs))
                    tcs.TrySetException(new IOException("bridge exited"));
            }
        }
    }

    private void HandleLine(string line)
    {
        using var doc = JsonDocument.Parse(line);
        var root = doc.RootElement;
        if (!root.TryGetProperty("kind", out var kindProp)) return;
        var kind = kindProp.GetString();

        if (kind == "res" && root.TryGetProperty("id", out var idProp))
        {
            int id = idProp.GetInt32();
            if (!_pending.TryRemove(id, out var tcs)) return;
            if (root.TryGetProperty("error", out var errProp) && !string.IsNullOrEmpty(errProp.GetString()))
            {
                tcs.TrySetException(new InvalidOperationException(errProp.GetString()));
                return;
            }
            var res = root.TryGetProperty("result", out var resProp) ? resProp.Clone() : default;
            tcs.TrySetResult(res);
        }
        else if (kind == "event")
        {
            var name = root.TryGetProperty("name", out var nProp) ? (nProp.GetString() ?? "") : "";
            var data = root.TryGetProperty("data", out var dProp) ? dProp.Clone() : default;
            EventReceived?.Invoke(name, data);
        }
    }

    public async ValueTask DisposeAsync()
    {
        _cts.Cancel();
        try { _stdin.Close(); } catch { }
        try
        {
            if (!_process.HasExited) _process.Kill(entireProcessTree: true);
        }
        catch { }
        try { await _readLoop.ConfigureAwait(false); } catch { }
        _process.Dispose();
        _writeLock.Dispose();
        _cts.Dispose();
    }
}
