# Security model

DevTote is a local desktop tool, **not a sandbox for untrusted content**. Open
only files and helper programs you are willing to let your normal user
account process. A renderer, `jq`, `curl`, or another installed executable
runs with DevTote's operating-system permissions.

## Execution and network boundaries

- Opening, editing, parsing, and previewing ordinary text does not run a
  document as code.
- A fenced Mermaid or PlantUML block of a file from outside the notes folder
  renders only after you allow it for that document: opening it shows the fence
  as source, and the program starts once you press **Allow and render**. The
  answer is the document's, asked once per document and again when its text
  changes, so such a file runs nothing just by being opened or scrolled.
- Notes read from your notes folder render their diagrams without asking: the
  text is your own, written and kept here, and being questioned about every
  note you open would be questioning your own work. A tutorial bundled with
  the app, and a file opened from elsewhere, are asked about.
- The dedicated Mermaid, PlantUML, QR, and jq panels run only when their Run
  action is used. Closing their tab cancels the associated work.
- The curl panel sends a request only after **Send**. It is an HTTP client,
  not a browser: redirects, proxies, certificate policy, authentication, and
  destination selection follow the local Go HTTP transport. Be deliberate
  about credentials, internal services, and redirect targets.
- Notes ask before opening an external web, mail, or file destination.
  Cancelling is the safe default. Other Markdown links use mygo's restricted
  link policy; no permission is inferred from merely rendering a link.
- Command paths in `settings.json` are executable configuration, not data.
  Do not copy command settings from an untrusted source.

## Resource limits

Current built-in limits are deliberately finite:

| Work | Limit |
| --- | --- |
| Editor files, Diff file inputs, and piped CLI input | 32 MiB, enforced while reading |
| General helper execution | 15 seconds; 4 MiB retained per stdout/stderr stream |
| Mermaid and PlantUML | 30 seconds; 1 MiB source; 16 MiB generated image |
| QR input / generated image | 64 KiB / 16 MiB |
| curl request | 20 seconds; 1 MiB response headers; 4 MiB response body |
| Markdown diagram cache | 16 entries per editor tab, with cancellation on eviction/close |
| Decoded images | 32 million pixels; compressed image read limits also apply at producers |

A helper that exceeds an output limit is reported as truncated/failed, not as
a successful complete result. These limits reduce accidental resource
exhaustion; they do not make malicious programs safe.

## Process lifetime

Each editor tab owns its helper contexts. Closing a tab cancels helpers and
makes late UI callbacks harmless. Window/application shutdown closes every
remaining tab.

On Darwin and Linux, helpers run in isolated process groups; cancellation
kills the group so renderer children such as Chromium are included. On
Windows, DevTote uses `Process.Kill` and `WaitDelay`: it terminates the direct
child, but **Windows descendant processes are not guaranteed to be killed**.
Other platforms retain the direct-process behavior. Check your process
manager after cancelling untrusted or malfunctioning helper trees.

PlantUML is started with `-DPLANTUML_SECURITY_PROFILE=SANDBOX`, which denies
document local-file and network includes. This is a PlantUML document
restriction, **not an operating-system sandbox for the PlantUML/Java
process**. Mermaid's Chromium process is likewise not sandboxed by DevTote.

## Files and data

File saves use a same-directory temporary file and atomic replacement where
the platform permits it, preserving existing regular-file permissions.
Settings and note writes use the same approach. New editor/note files use
`0644` and settings use `0600`, subject to the platform and umask. DevTote does
not encrypt files, notes, settings, HTTP content, or helper diagnostics.

Built-in samples may use the language active when first created. Switching
language never rewrites existing notes or user recipes. Diagnostics from
external programs remain available so that failures are not hidden by
translation.

## Reporting a vulnerability

Until the repository enables a private reporting channel, contact the
repository owner through GitHub rather than publishing sensitive exploit
details. Include the affected version/commit, platform, helper versions,
reproduction steps, and expected impact. Do not include real credentials or
private documents.
