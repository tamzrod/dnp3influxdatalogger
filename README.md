# DNP3 Influx Data Logger

**A DNP3 to InfluxDB data logging application**

[![License](https://img.shields.io/badge/License-MIT-blue.svg)](LICENSE)

---

## Overview

DNP3 Influx Data Logger is a data logging application that polls DNP3 outstations and writes measurements to InfluxDB. It is built using the native Go [dnp3](https://github.com/tamzrod/dnp3) library.

### Purpose

- Poll DNP3 outstations for real-time data
- Transform DNP3 measurements into time-series data
- Write data to InfluxDB for visualization and analysis
- Support critical infrastructure monitoring

### Goals

1. **Reliable Data Collection** — Continuous polling of DNP3 outstations
2. **Accurate Time-Series Data** — Preserve temporal precision in measurements
3. **Flexible Configuration** — Support diverse DNP3 and InfluxDB deployments
4. **Production Ready** — Robust error handling and logging
5. **Contribute to Library** — Missing functionality contributed upstream

---

## Architecture

```
┌─────────────┐     DNP3      ┌───────────────────┐
│  Outstation  │◄────────────►│  Data Logger      │
│  (SCADA)     │              │  (Go Application) │
└─────────────┘              └────────┬──────────┘
                                       │ Write
                                       ▼
                              ┌───────────────────┐
                              │    InfluxDB       │
                              │  (Time-Series DB)  │
                              └───────────────────┘
```

### Key Components

| Component | Description |
|-----------|-------------|
| **DNP3 Client** | Polls outstations using tamzrod/dnp3 library |
| **Data Transformer** | Converts DNP3 measurements to InfluxDB format |
| **InfluxDB Writer** | Handles batch writing to InfluxDB |
| **Configuration** | YAML-based configuration management |

---

## Technology Stack

| Layer | Technology |
|-------|------------|
| **Language** | Go 1.22+ |
| **DNP3 Library** | [tamzrod/dnp3](https://github.com/tamzrod/dnp3) |
| **Time-Series DB** | InfluxDB |
| **Configuration** | YAML |

---

## Repository Philosophy

### Evidence-Based Development

This project follows an evidence-based approach to software development:

1. **Investigation Before Implementation** — Every significant decision is investigated
2. **KDE Governance** — All decisions pass through the Knowledge Discovery Engine
3. **Human Authorization** — Humans retain final approval authority
4. **Transparent Reasoning** — All decisions are documented with evidence

### Contributing to the Library

The DNP3 library is under active development. When implementation reveals:
- Missing functionality
- Defects
- Required APIs

These are contributed to the [dnp3 library](https://github.com/tamzrod/dnp3) rather than being permanently worked around in this application.

---

## KDE Integration

This project uses the **Knowledge Discovery Engine (KDE)** for governance:

- Systematic investigation framework
- Evidence-based decision making
- Transparent reasoning chains
- Continuous learning and improvement

### Key Directories

| Directory | Purpose |
|-----------|---------|
| `.kde/` | KDE runtime and framework |
| `docs/` | Human-readable documentation |
| `laboratory/` | Investigations and decisions |

---

## Getting Started

### Prerequisites

| Requirement | Version | Notes |
|-------------|---------|-------|
| Go | 1.22+ | Primary language |
| Git | Latest | Version control |
| InfluxDB | 2.x | Time-series database |

### Installation

```bash
# Clone the repository
git clone https://github.com/tamzrod/dnp3influxdatalogger.git
cd dnp3influxdatalogger

# Install dependencies
go mod download

# Build the application
go build -o dnp3influxdatalogger ./cmd/

# Run configuration (edit config.yaml)
cp config.example.yaml config.yaml
```

### Configuration

Edit `config.yaml` with your outstation and InfluxDB settings:

```yaml
outstation:
  address: "192.168.1.100"
  port: 20000

influxdb:
  url: "http://localhost:8086"
  org: "my-org"
  bucket: "dnp3"
  token: "my-token"
```

---

## Development Methodology

### Investigation Lifecycle

```
┌─────────────────────────────────────────────────────────┐
│                    INVESTIGATION                         │
│  ┌─────────┐   ┌─────────┐   ┌─────────┐                │
│  │ Research │ → │ Analyze │ → │ Conclude │               │
│  └─────────┘   └─────────┘   └─────────┘                │
└─────────────────────────────────────────────────────────┘
                          │
                          ▼
┌─────────────────────────────────────────────────────────┐
│                    HUMAN REVIEW                           │
│  ┌─────────────┐   ┌─────────────┐                      │
│  │  Approved  │ or │  Rejected   │                      │
│  └─────────────┘   └─────────────┘                      │
└─────────────────────────────────────────────────────────┘
                          │
                          ▼
┌─────────────────────────────────────────────────────────┐
│                    DECISION RECORD                        │
│  ┌─────────────────────────────────────────┐            │
│  │  Technology Decision Record (TDR)        │            │
│  └─────────────────────────────────────────┘            │
└─────────────────────────────────────────────────────────┘
```

---

## Repository Structure

```
dnp3influxdatalogger/
├── .kde/                    # KDE Runtime
│   ├── bootstrap/           # Bootstrap configuration
│   ├── runtime/             # Core runtime system
│   ├── engines/            # Investigation engines
│   ├── experts/            # Domain expert knowledge
│   ├── knowledge/          # Engineering knowledge base
│   ├── governance/         # Governance policies
│   ├── seeds/              # Seed knowledge
│   ├── commands/           # System commands
│   ├── capabilities/       # System capabilities
│   ├── templates/          # Artifact templates
│   └── verification/       # Verification system
│
├── docs/                    # Human Documentation
│   ├── application/        # Application documentation
│   └── kde/                # KDE methodology
│       ├── methodology/    # Development methodology
│       ├── principles/      # Engineering principles
│       ├── governance/      # Governance policies
│       ├── runtime-concepts/# KDE concepts
│       ├── reviews/         # KDE reviews
│       └── history/         # KDE history
│
├── laboratory/             # Engineering Laboratory
│   ├── decisions/          # Technology Decision Records
│   ├── investigations/     # Investigation documents
│   ├── methodology/         # Development methodology
│   ├── experiments/         # Laboratory experiments
│   ├── evidence/           # Evidence artifacts
│   ├── planning/            # Planning documents
│   └── reviews/             # Review documents
│
├── cmd/                    # Command-line entry points
│
├── internal/               # Internal packages
│
├── pkg/                    # Public packages
│
├── config.yaml             # Application configuration
│
├── go.mod                  # Go module definition
├── go.sum                  # Go module checksums
│
├── README.md               # This document
├── LICENSE                 # MIT License
└── .gitignore              # Git ignore rules
```

---

## Contributing

### How to Contribute

1. **Read the Documentation** — Start with [docs/](docs/) and approved TDRs
2. **Understand the Methodology** — Review [docs/kde/methodology/](docs/kde/methodology/)
3. **Follow the Investigation Process** — Don't implement without investigation
4. **Get Human Approval** — Significant changes require human authorization
5. **Contribute to Library** — Missing functionality goes to [dnp3](https://github.com/tamzrod/dnp3)

### Contribution Types

| Type | Process |
|------|---------|
| Bug Reports | Open issue with evidence |
| Feature Requests | Propose via investigation |
| Documentation | Submit PR to [docs/](docs/) |
| Library Changes | Submit PR to [dnp3](https://github.com/tamzrod/dnp3) |
| Code Changes | Implement after approval |

---

## License

DNP3 Influx Data Logger is open-source software released under the [MIT License](LICENSE).

---

## Further Reading

| Document | Description |
|----------|-------------|
| [Documentation Hub](docs/) | Full documentation directory |
| [KDE Methodology](docs/kde/) | Engineering methodology |
| [DNP3 Library](https://github.com/tamzrod/dnp3) | DNP3 protocol implementation |

---

*Last updated: 2026-07-25*
