#!/bin/bash
# Keep the fixture suite out of the signed-in user's configuration and services.
set -euo pipefail
export GOPATH GOCACHE
GOPATH=$(go env GOPATH)
GOCACHE=$(go env GOCACHE)
work=$(mktemp -d)
trap 'rm -rf "$work"' EXIT
export HOME="$work/home" XDG_STATE_HOME="$work/state" XDG_CONFIG_HOME="$work/config"
export OMEGA_GUARD="$work/attempts"
mkdir -p "$HOME" "$work/bin"
for tool in tccutil killall launchctl defaults open osascript sudo softwareupdate; do
    cat > "$work/bin/$tool" <<'STUB'
#!/bin/sh
echo "${0##*/}" >> "$OMEGA_GUARD"
exit 99
STUB
    chmod +x "$work/bin/$tool"
done
export PATH="$work/bin:$PATH"
go test -count=1 -race ./internal/{macos,cli,scheduler,macrun,agent} \
    -run '^Test(ScopedResetVerification|ResetPermissionRejectsUnscopedRows|PruneDeadPermissions|PruneUnavailableVolumeAndReinstall|PendingJournalRecovery|PendingJournalNoSpace|RecoverInterruptedJob|LaunchdUndoConflict|DockTargetConflict|PreferenceUndoGuard|RestoreOriginalShortcutFields|MacAgentRecovery|InstallMac|InstallFailsWhenLaunchdRefuses|SelfUninstallPreservesRecovery|Review.*|MacReview.*|MacShare|MacStatusReadOnly|MacMCPReview|MacManualExamples|MacUndoPreviewPages|MacDryRunRejectsOtherOperations|UnattendedLeavesPersonalSetupAlone|OwnershipGuard|MacScheduleUpgrade|StartupCancellation)$'
if [[ -s "$OMEGA_GUARD" ]]; then
    cat "$OMEGA_GUARD" >&2
    exit 1
fi
