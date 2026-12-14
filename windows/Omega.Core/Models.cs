using System.Text.Json.Serialization;

namespace Omega.Core;

public sealed class InfoDto
{
    [JsonPropertyName("version")] public string Version { get; set; } = "";
    [JsonPropertyName("os")] public string Os { get; set; } = "";
    [JsonPropertyName("lang")] public string Lang { get; set; } = "";
    [JsonPropertyName("demo")] public bool Demo { get; set; }
    [JsonPropertyName("tagline")] public string Tagline { get; set; } = "";
    [JsonPropertyName("tasks")] public List<TaskItemDto> Tasks { get; set; } = new();
    [JsonPropertyName("languages")] public List<LanguageDto> Languages { get; set; } = new();
    [JsonPropertyName("provider")] public string Provider { get; set; } = "";
    [JsonPropertyName("ready")] public bool Ready { get; set; }
    [JsonPropertyName("lastRun")] public string? LastRun { get; set; }
    [JsonPropertyName("text")] public Dictionary<string, string> Text { get; set; } = new();
}

public sealed class TaskItemDto
{
    [JsonPropertyName("id")] public string Id { get; set; } = "";
    [JsonPropertyName("title")] public string Title { get; set; } = "";
    [JsonPropertyName("detail")] public string Detail { get; set; } = "";
}

public sealed class LanguageDto
{
    [JsonPropertyName("code")] public string Code { get; set; } = "";
    [JsonPropertyName("name")] public string Name { get; set; } = "";
}

public sealed class SessionInfoDto
{
    [JsonPropertyName("provider")] public string? Provider { get; set; }
    [JsonPropertyName("model")] public string? Model { get; set; }
    [JsonPropertyName("task")] public string? Task { get; set; }
    [JsonPropertyName("mode")] public string? Mode { get; set; }
}

public sealed class SessionStatsDto
{
    [JsonPropertyName("model")] public string? Model { get; set; }
    [JsonPropertyName("input")] public long Input { get; set; }
    [JsonPropertyName("output")] public long Output { get; set; }
    [JsonPropertyName("cost")] public double Cost { get; set; }
    [JsonPropertyName("costKnown")] public bool CostKnown { get; set; }
    [JsonPropertyName("seconds")] public double Seconds { get; set; }
}

public sealed class ChoiceDto
{
    [JsonPropertyName("id")] public string Id { get; set; } = "";
    [JsonPropertyName("label")] public string Label { get; set; } = "";
    [JsonPropertyName("detail")] public string? Detail { get; set; }
    [JsonPropertyName("impact")] public string? Impact { get; set; }
    [JsonPropertyName("risk")] public string? Risk { get; set; }
}

public sealed class SessionMessageDto
{
    [JsonPropertyName("kind")] public string Kind { get; set; } = "";
    [JsonPropertyName("seq")] public int? Seq { get; set; }
    [JsonPropertyName("id")] public int? Id { get; set; }
    [JsonPropertyName("text")] public string? Text { get; set; }
    [JsonPropertyName("tool")] public string? Tool { get; set; }
    [JsonPropertyName("arg")] public string? Arg { get; set; }
    [JsonPropertyName("command")] public string? Command { get; set; }
    [JsonPropertyName("reason")] public string? Reason { get; set; }
    [JsonPropertyName("risk")] public string? Risk { get; set; }
    [JsonPropertyName("always")] public bool? Always { get; set; }
    [JsonPropertyName("failed")] public bool? Failed { get; set; }
    [JsonPropertyName("exitCode")] public int? ExitCode { get; set; }
    [JsonPropertyName("seconds")] public double? Seconds { get; set; }
    [JsonPropertyName("mode")] public string? Mode { get; set; }
    [JsonPropertyName("choices")] public List<ChoiceDto>? Choices { get; set; }
    [JsonPropertyName("multi")] public bool? Multi { get; set; }
    [JsonPropertyName("stats")] public SessionStatsDto? Stats { get; set; }
}

public sealed class AppSettingsDto
{
    [JsonPropertyName("language")] public string Language { get; set; } = "auto";
    [JsonPropertyName("approval")] public string Approval { get; set; } = "dangerous";
    [JsonPropertyName("effort")] public string? Effort { get; set; }
    [JsonPropertyName("timeout")] public string Timeout { get; set; } = "2m";
    [JsonPropertyName("catalog")] public bool Catalog { get; set; }
    [JsonPropertyName("model")] public string Model { get; set; } = "auto";
    [JsonPropertyName("path")] public string Path { get; set; } = "";
}

public sealed class ModelChoiceDto
{
    [JsonPropertyName("id")] public string Id { get; set; } = "";
    [JsonPropertyName("label")] public string Label { get; set; } = "";
    [JsonPropertyName("detail")] public string? Detail { get; set; }
    [JsonPropertyName("badge")] public string? Badge { get; set; }
}

public sealed class ProviderStatusDto
{
    [JsonPropertyName("name")] public string Name { get; set; } = "";
    [JsonPropertyName("label")] public string Label { get; set; } = "";
    [JsonPropertyName("keyURL")] public string? KeyUrl { get; set; }
    [JsonPropertyName("local")] public bool Local { get; set; }
    [JsonPropertyName("optionalKey")] public bool OptionalKey { get; set; }
    [JsonPropertyName("hasKey")] public bool HasKey { get; set; }
    [JsonPropertyName("status")] public string? Status { get; set; }
    [JsonPropertyName("current")] public bool Current { get; set; }
    [JsonPropertyName("asksURL")] public bool AsksUrl { get; set; }
    [JsonPropertyName("baseURL")] public string? BaseUrl { get; set; }
    [JsonPropertyName("defaultURL")] public string? DefaultUrl { get; set; }
}

public sealed class SetupResultDto
{
    [JsonPropertyName("provider")] public string Provider { get; set; } = "";
    [JsonPropertyName("model")] public string? Model { get; set; }
    [JsonPropertyName("notes")] public List<string>? Notes { get; set; }
}

public sealed class StepInfoDto
{
    [JsonPropertyName("id")] public string Id { get; set; } = "";
    [JsonPropertyName("name")] public string Name { get; set; } = "";
    [JsonPropertyName("category")] public string Category { get; set; } = "";
    [JsonPropertyName("risk")] public string Risk { get; set; } = "";
    [JsonPropertyName("dangerous")] public bool Dangerous { get; set; }
    [JsonPropertyName("installed")] public bool Installed { get; set; }
    [JsonPropertyName("skipped")] public bool Skipped { get; set; }
}

public sealed class RoutineStepDto
{
    [JsonPropertyName("id")] public string Id { get; set; } = "";
    [JsonPropertyName("label")] public string Label { get; set; } = "";
    [JsonPropertyName("here")] public bool Here { get; set; }
    [JsonPropertyName("stops")] public bool Stops { get; set; }
}

public sealed class RoutineDto
{
    [JsonPropertyName("name")] public string Name { get; set; } = "";
    [JsonPropertyName("default")] public bool IsDefault { get; set; }
    [JsonPropertyName("steps")] public List<RoutineStepDto> Steps { get; set; } = new();
    [JsonPropertyName("stop_on_fail")] public List<string> StopOnFail { get; set; } = new();
    [JsonPropertyName("only_below_free_gb")] public double OnlyBelowFreeGb { get; set; }
    [JsonPropertyName("days")] public List<string> Days { get; set; } = new();
    [JsonPropertyName("options")] public string? Options { get; set; }
}

public sealed class RoutinesInfoDto
{
    [JsonPropertyName("default")] public string Default { get; set; } = "";
    [JsonPropertyName("routines")] public List<RoutineDto> Routines { get; set; } = new();
    [JsonPropertyName("path")] public string Path { get; set; } = "";
}

public sealed class DiskTreeEntryDto
{
    [JsonPropertyName("path")] public string Path { get; set; } = "";
    [JsonPropertyName("name")] public string Name { get; set; } = "";
    [JsonPropertyName("size")] public long Size { get; set; }
    [JsonPropertyName("trashable")] public bool Trashable { get; set; }
}

public sealed class DiskTreeReportDto
{
    [JsonPropertyName("folder")] public string Folder { get; set; } = "";
    [JsonPropertyName("depth")] public int Depth { get; set; }
    [JsonPropertyName("limit")] public int Limit { get; set; }
    [JsonPropertyName("entries")] public List<DiskTreeEntryDto>? Entries { get; set; }
    [JsonPropertyName("more")] public int? More { get; set; }
}

public sealed class DiskTreeMoveResultDto
{
    [JsonPropertyName("path")] public string Path { get; set; } = "";
    [JsonPropertyName("detail")] public string Detail { get; set; } = "";
    [JsonPropertyName("ok")] public bool Ok { get; set; }
}

public sealed class CheckReportDto
{
    [JsonPropertyName("ok")] public bool Ok { get; set; }
    [JsonPropertyName("lines")] public List<string> Lines { get; set; } = new();
}

public sealed class MonitorDto
{
    [JsonPropertyName("free_bytes")] public ulong FreeBytes { get; set; }
    [JsonPropertyName("total_bytes")] public ulong TotalBytes { get; set; }
    [JsonPropertyName("free_pct")] public double FreePct { get; set; }
    [JsonPropertyName("last_run")] public string? LastRun { get; set; }
    [JsonPropertyName("plan_pending")] public bool PlanPending { get; set; }
    [JsonPropertyName("plan_actions")] public int PlanActions { get; set; }
    [JsonPropertyName("alert")] public string? Alert { get; set; }
}

public sealed class ToolInfoDto
{
    [JsonPropertyName("id")] public string Id { get; set; } = "";
    [JsonPropertyName("group")] public string? Group { get; set; }
    [JsonPropertyName("title")] public string? Title { get; set; }
    [JsonPropertyName("detail")] public string? Detail { get; set; }
    [JsonPropertyName("command")] public string? Command { get; set; }
    [JsonPropertyName("arg")] public string? Arg { get; set; }
    [JsonPropertyName("default")] public string? DefaultArg { get; set; }
}

public sealed class RunInfoDto
{
    [JsonPropertyName("name")] public string Name { get; set; } = "";
    [JsonPropertyName("time")] public string? Time { get; set; }
    [JsonPropertyName("ago")] public string? Ago { get; set; }
    [JsonPropertyName("size")] public long? Size { get; set; }
    [JsonPropertyName("title")] public string? Title { get; set; }
}

public sealed class SkillAgentDto
{
    [JsonPropertyName("id")] public string Id { get; set; } = "";
    [JsonPropertyName("name")] public string Name { get; set; } = "";
    [JsonPropertyName("installed")] public bool Installed { get; set; }
    [JsonPropertyName("skills")] public int Skills { get; set; }
}

public sealed class SkillInfoDto
{
    [JsonPropertyName("name")] public string Name { get; set; } = "";
    [JsonPropertyName("description")] public string? Description { get; set; }
    [JsonPropertyName("visible")] public List<string>? Visible { get; set; }
    [JsonPropertyName("problems")] public int? Problems { get; set; }
}

public sealed class SkillsViewDto
{
    [JsonPropertyName("agents")] public List<SkillAgentDto> Agents { get; set; } = new();
    [JsonPropertyName("skills")] public List<SkillInfoDto> Skills { get; set; } = new();
}

public sealed class ConfigureCheckDto
{
    [JsonPropertyName("id")] public string Id { get; set; } = "";
    [JsonPropertyName("title")] public string Title { get; set; } = "";
    [JsonPropertyName("why")] public string? Why { get; set; }
    [JsonPropertyName("current")] public string? Current { get; set; }
    [JsonPropertyName("recommended")] public string? Recommended { get; set; }
    [JsonPropertyName("ok")] public bool Ok { get; set; }
    [JsonPropertyName("blocked")] public string? Blocked { get; set; }
}

public sealed class ConfigureToolDto
{
    [JsonPropertyName("id")] public string Id { get; set; } = "";
    [JsonPropertyName("name")] public string Name { get; set; } = "";
    [JsonPropertyName("installed")] public bool Installed { get; set; }
    [JsonPropertyName("pending")] public int? Pending { get; set; }
    [JsonPropertyName("checks")] public List<ConfigureCheckDto>? Checks { get; set; }
}

public sealed class ConfigureReportDto
{
    [JsonPropertyName("tools")] public List<ConfigureToolDto> Tools { get; set; } = new();
    [JsonPropertyName("disk")] public List<ConfigureCheckDto> Disk { get; set; } = new();
    [JsonPropertyName("disk_text")] public string? DiskText { get; set; }
    [JsonPropertyName("free_text")] public string? FreeText { get; set; }
}

public sealed class AgentGroupDto
{
    [JsonPropertyName("id")] public string Id { get; set; } = "";
    [JsonPropertyName("agent")] public string? Agent { get; set; }
    [JsonPropertyName("title")] public string? Title { get; set; }
    [JsonPropertyName("memory")] public string? Memory { get; set; }
    [JsonPropertyName("age")] public string? Age { get; set; }
}

public sealed class AgentSessionDto
{
    [JsonPropertyName("pid")] public int Pid { get; set; }
    [JsonPropertyName("agent")] public string? Agent { get; set; }
    [JsonPropertyName("title")] public string? Title { get; set; }
    [JsonPropertyName("status")] public string? Status { get; set; }
    [JsonPropertyName("state")] public string? State { get; set; }
    [JsonPropertyName("memory")] public string? Memory { get; set; }
    [JsonPropertyName("current")] public bool Current { get; set; }
}

public sealed class AgentsViewDto
{
    [JsonPropertyName("supported")] public bool Supported { get; set; }
    [JsonPropertyName("known")] public string? Known { get; set; }
    [JsonPropertyName("count")] public int Count { get; set; }
    [JsonPropertyName("memory")] public string? Memory { get; set; }
    [JsonPropertyName("leftovers")] public List<AgentGroupDto> Leftovers { get; set; } = new();
    [JsonPropertyName("sessions")] public List<AgentSessionDto> Sessions { get; set; } = new();
}
