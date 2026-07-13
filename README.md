# 🩺 OpsDoctor

OpsDoctor is a modular, high-performance DevOps and Network Diagnostics Workbench running entirely in your terminal. Designed for systems administrators, network engineers, and DevOps professionals, it provides a multitasking terminal interface (TUI) to concurrently debug and diagnose network connectivity, DNS latency, SSL/TLS certificates, HTTP status, and system routing paths.

---

## 🚀 Key Features

*   **Multitasking Worker Pool**: Run multiple diagnostic checks concurrently (e.g., pinging 10 targets while checking SSL certificates and tracing routes) without freezing the user interface.
*   **Intuitive DevOps Workbench UI**: Responsive Elm-inspired TUI layout utilizing Bubble Tea, complete with:
    *   **Sidebar**: Quick navigation between diagnostic tools.
    *   **Main Workspace**: Comprehensive diagnostic reports categorized by **Summary** (Health Score and findings), **Details** (technical key-value maps), and **Raw** (underlying raw packet/response headers).
    *   **Task Bar**: Real-time progress bar tracking queued, running, cancelled, and finished tasks.
    *   **Status Bar**: Live stats displaying tool names, focus panels, success/warning/failure counters, and shortcut hints.
*   **Non-Interactive CLI Execution**: Full automation capability supporting standard CLI executions with structured JSON, YAML, table, and plain text outputs (ideal for pipelines).
*   **Unified Health Engine**: Auto-analyzes raw tool results, categorizes severities (Info, Warning, Critical, Healthy), provides actionable suggestions, and computes a score from 0 to 100.
*   **SQL-backed History & Persistence** (Phase 2): Review past diagnostic checks, rerun previously executed tasks, search/filter results, or export datasets.

---

## 🎨 UI Preview

*(Place terminal screenshot here)*

```text
┌───────────────────────────┬────────────────────────────────────────────────────────────────────────────────────────┐
│ 🩺 OPSDOCTOR              │ 📂 WORKSPACE ── PING DOCTOR                                                            │
│                           │                                                                                        │
│ 📊 Dashboard              │   [S] Summary   │   [D] Details   │   [L] Raw Logs                                         │
│ 🔒 SSL Checker            │ ───────────────────────────────────────────────────────────────────────────────────────│
│ 🌐 DNS Checker            │ Target: 8.8.8.8  │  Status: Success  │  Progress: 100%  │  ID: ab3fd2                      │
│ 🔍 HTTP Inspector         │                                                                                        │
│ ➔ 🩺 Ping Doctor          │  ╭──────────────────────────╮                                                          │
│ 🗺️ Traceroute              │  │ HEALTH SCORE: 100/100   │                                                          │
│ ⚡ MTR-like Trace          │  ╰──────────────────────────╯                                                          │
│ 🛣️ BGP / ASN Trace         │                                                                                        │
│ 🔌 TCP Port Checker       │ Summary Result:                                                                        │
│ 📋 WHOIS Lookup            │   All checks passed successfully for target 8.8.8.8.                                   │
│ ℹ️ IP Information         │                                                                                        │
│ 🔄 Reverse DNS            │ ✔ No issues detected. The target is healthy.                                           │
│                           │                                                                                        │
├───────────────────────────┴────────────────────────────────────────────────────────────────────────────────────────┤
│ ⚡ TASK MANAGER (Multitasking Pool)                                                                                │
│ ID       │ Tool            │ Target                    │ Status     │ Progress        │ Duration                   │
│ ─────────┼─────────────────┼───────────────────────────┼────────────┼─────────────────┼──────────────────────────  │
│ ab3fd2   │ Ping Doctor     │ 8.8.8.8                   │  SUCCESS   │ [██████████]100%│ 1.50s                      │
│ 902fac   │ SSL Checker     │ google.com                │  RUNNING   │ [████      ] 40%│ 0.85s                      │
├────────────────────────────────────────────────────────────────────────────────────────────────────────────────────┤
│  FOCUS: TASKBAR   TOOL: PING DOCTOR   🏃 1 │ ✔ 1 │ ⚠️ 0 │ ❌ 0             Press [?] Help │ [Ctrl+N] New Task │ [Tab] Focus │
└────────────────────────────────────────────────────────────────────────────────────────────────────────────────────┘
```

---

## ⌨️ Shortcut Reference

| Key | Action |
|---|---|
| `q` | Quit application immediately |
| `?` | Toggle the Help Modal listing keyboard shortcuts |
| `Ctrl+N` | Open the New Task creation form |
| `Ctrl+C` | Force cancel the selected running task |
| `Tab` | Focus next panel (Sidebar ➔ Workspace ➔ Taskbar) |
| `Shift+Tab` | Focus previous panel |
| `Enter` | Confirm task creation / Select active item |
| `Esc` | Dismiss modals |
| `s` | Switch Workspace to **Summary** view |
| `d` | Switch Workspace to **Details** view |
| `l` | Switch Workspace to **Raw** log/output view |
| `x` | Delete selected task |
| `r` | Re-run selected task with identical inputs |
| `1` to `9` | Move sidebar focus directly to tools 1-9 |

---

## 🛠️ Build & Installation

### Prerequisites

*   Go 1.24 or newer

### Building from Source

Clone the repository and build the binary:

```bash
git clone https://github.com/hadit/opsdoctor.git
cd opsdoctor
make build
```

The compiled binary will be located in the root directory as `opsdoctor`.

---

## 🏁 How to Run

### Interactive TUI Workbench

Launch the full interactive environment:

```bash
./opsdoctor
```

Or explicitly call the TUI command:

```bash
./opsdoctor tui
```

### Non-Interactive CLI Commands

Generate diagnostics directly to your stdout using output format configuration (`table`, `json`, `yaml`, `plain`):

```bash
# Check SSL configuration
./opsdoctor ssl example.com --output json

# Query specific DNS records
./opsdoctor dns example.com --type MX --output yaml

# Run ping diagnostics
./opsdoctor ping 8.8.8.8 --output plain

# Run port scans on custom TCP ports
./opsdoctor tcp scanme.nmap.org --ports 22,80,443 --output table
```

---

## 🏗️ Architecture Design

For a full breakdown of the architecture, data models, worker pool event flows, and network privileges resolution, please see [architecture_design.md](file:///home/hadit/.gemini/antigravity-cli/brain/b99a9e5e-fd4d-4d03-bacc-d346ec0a5089/architecture_design.md).

---

## ⚙️ Configuration

Configurations are loaded from local directories or user home directories (e.g., `~/.config/opsdoctor/config.yaml`).

Example `config.yaml`:

```yaml
theme: "dark"
timeout_sec: 30
worker_count: 4
dns_resolvers:
  - "1.1.1.1"
  - "8.8.8.8"
ssl_expiry_warning_days: 14
ping_interval_ms: 1000
ping_packet_count: 4
history_enabled: true
history_retention_days: 30
```

Environment variables prefixed with `OPSDOCTOR_` can also be used to override settings (e.g. `OPSDOCTOR_WORKER_COUNT=8`).

---

## 🗺️ Roadmap & Phase Progression

-   **Phase 1 (Completed)**: Core TUI engine shell, workspace, modal forms, worker pool manager, mock task executor, and Cobra/Viper CLI setup.
-   **Phase 2**: Full SSL Certificate Checker, Multi-resolver DNS Checker, Ping Doctor backend, SQL history persistence, and JSON exporter.
-   **Phase 3**: ICMP/UDP/TCP Traceroute, MTR-like live hops scanner, BGP/ASN lookup adapter, HTTP timeline inspector, and port scanner preset configs.
-   **Phase 4**: WHOIS & Geolocation adapters, local network interface inspector, default gateway and route list, user settings panel, and plugin integration.
