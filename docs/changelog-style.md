# Changelog style (benefits first)

Release notes should tell a user what got better on their machine, not only
which packages moved. Keep a short technical footnote when maintainers need it.

## Template

```markdown
## vX.Y.Z

### For you
- **Safer cleanups:** … (Trash / restore / plan digest — what you can undo)
- **When a step fails:** … (diagnose → fix — the demo topgrade cannot match)
- **Agents / MCP:** … (what an agent can call without raw `rm`)
- **Platform:** … (Mac / Linux / Windows — only if the user feels it)

### Under the hood
- …
```

## Rules

1. Lead with outcomes (“you can restore deleted caches”) before filenames.
2. Name the competitor gap only when it is honest and demonstrated.
3. Do not claim malware AV, store distribution, or features that are still
   partial — link the manual or TODO instead.
4. Security-relevant changes get their own bullet under **For you**, even if
   the diff is one file.
