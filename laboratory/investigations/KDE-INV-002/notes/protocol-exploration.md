# Protocol Exploration Notes

**Investigation**: KDE-INV-002
**Date**: 2026-07-25
**Purpose**: Document DNP3 protocol findings from tamzrod/dnp3 library

---

## DNP3 Protocol Overview

### What is DNP3?

**DNP3** (Distributed Network Protocol 3) is a SCADA communication protocol widely used in:
- Electric utility systems
- Water/wastewater treatment
- Oil and gas pipelines
- Industrial automation

**Standard**: IEEE 1815-2012 (formerly IEEE 1379)

### Protocol Characteristics

| Characteristic | Value |
|---------------|-------|
| Transport | TCP/IP, Serial |
| Address Range | 0-65534 (16-bit) |
| Broadcast | 0xFFFF |
| Max Frame Size | 302 bytes |
| Max APDU Size | ~292 bytes |
| Layers | Data Link, Transport, Application |

---

## Layer Architecture

### Three-Layer Model

```
┌─────────────────────────────────────────────────────────────────┐
│                    APPLICATION LAYER                             │
│  ┌────────────────────────────────────────────────────────────┐ │
│  │ Function Codes (READ, WRITE, CONTROL, etc.)                  │ │
│  │ Object Groups (Binary Input, Analog Input, etc.)            │ │
│  │ Internal Indication (IIN)                                   │ │
│  └────────────────────────────────────────────────────────────┘ │
│                              │                                  │
│                              ▼                                  │
│  ┌────────────────────────────────────────────────────────────┐ │
│  │ TRANSPORT LAYER                                             │ │
│  │ - 1-byte header (FIR, FIN, Sequence)                        │ │
│  │ - Fragmentation (up to 64 fragments)                        │ │
│  └────────────────────────────────────────────────────────────┘ │
│                              │                                  │
│                              ▼                                  │
│  ┌────────────────────────────────────────────────────────────┐ │
│  │ DATA LINK LAYER                                             │ │
│  │ - 2-byte sync (0x0564)                                      │ │
│  │ - 1-byte length                                             │ │
│  │ - 1-byte control                                            │ │
│  │ - 2-byte destination                                         │ │
│  │ - 2-byte source                                             │ │
│  │ - CRC-16-DNP error checking                                 │ │
│  └────────────────────────────────────────────────────────────┘ │
│                              │                                  │
│                              ▼                                  │
│                         TCP/IP                                  │
└─────────────────────────────────────────────────────────────────┘
```

---

## Key Protocol Features

### 1. Master-Outstation Roles

```
Master (Client)
├── Initiates all communication
├── Polls outstations for data
├── Issues control commands
└── Manages system-wide operations

Outstation (Server)
├── Waits for Master requests
├── Responds with data
├── Generates events (unsolicited)
└── Executes control commands
```

### 2. Data Classes

| Class | Description | Typical Use |
|-------|-------------|-------------|
| Class 0 | Static data | Current point values |
| Class 1 | High priority events | Alarms, trips |
| Class 2 | Medium priority events | Status changes |
| Class 3 | Low priority events | Trend data |

### 3. Point Types

| Group | Type | Example |
|-------|------|---------|
| 1 | Binary Input | Breaker status |
| 2 | Binary Input Event | Status change with time |
| 10 | Binary Output | Control output |
| 11 | Binary Output Event | Control feedback |
| 20 | Counter | Energy pulse counter |
| 21 | Counter Event | Counter change |
| 30 | Analog Input | Voltage, current |
| 32 | Analog Input Event | Analog change |
| 40 | Analog Output | Setpoint |

---

## tamzrod/dnp3 Library Analysis

### Package Structure

```
tamzrod-dnp3/
├── internal/
│   ├── al/           # Application Layer
│   │   ├── application.go
│   │   ├── function_codes.go
│   │   └── application_test.go
│   ├── dll/          # Data Link Layer
│   │   ├── frame/
│   │   │   └── frame.go
│   │   ├── link/
│   │   │   └── link.go
│   │   └── crc/
│   │       └── crc16.go
│   ├── tl/           # Transport Layer
│   │   └── transport.go
│   ├── master/       # Master implementation
│   │   └── master.go
│   └── sa/           # Secure Authentication
│       ├── sa.go
│       └── (subpackages)
├── docs/
│   ├── protocol/
│   │   └── dnp3/     # 35 protocol documents
│   └── (other docs)
└── test/
    └── conformance/  # Test infrastructure
```

### Application Layer (al)

**File**: `internal/al/application.go`

**Implemented**:
- ✅ APDU structure (AppControl, FuncCode, Data)
- ✅ Application control byte handling
- ✅ IIN (Internal Indication) encoding/decoding
- ✅ Response structure
- ✅ Request/Response builders

**Not Implemented**:
- ❌ Object header encoding
- ❌ Point data encoding (binary, analog, counter)
- ❌ Variation-specific formats
- ❌ Qualifier handling

### Data Link Layer (dll)

**File**: `internal/dll/frame/frame.go`

**Implemented**:
- ✅ Complete frame structure
- ✅ Sync byte detection (0x05 0x64)
- ✅ Control byte encoding/decoding
- ✅ Address handling (big-endian)
- ✅ CRC-16-DNP calculation
- ✅ Frame encoding/decoding
- ✅ Broadcast detection

**Status**: **COMPLETE** - Production quality

### Transport Layer (tl)

**File**: `internal/tl/transport.go`

**Implemented**:
- ✅ Fragment structure
- ✅ FIR/FIN/Seq handling
- ✅ Fragmentation (Fragmentize)
- ✅ Reassembly (Reassembler)
- ✅ Sequence validation
- ✅ Multi-fragment support

**Status**: **COMPLETE** - Production quality

### Master (master)

**File**: `internal/master/master.go`

**Implemented**:
- ✅ State machine (6 states)
- ✅ Configuration structure
- ✅ Outstation registry
- ✅ Poll type definitions
- ✅ Poll request building
- ✅ Control request building
- ✅ Retry logic (basic)

**Not Implemented**:
- ❌ TCP transport
- ❌ Connection management
- ❌ Link reset handling
- ❌ Automatic polling
- ❌ Full response parsing
- ❌ Time synchronization

**Status**: **PARTIAL** - Logic framework only

### Secure Authentication (sa)

**Status**: **SKELETON** - Framework only

---

## Protocol Documents Analysis

### Document Coverage (35 documents)

| Category | Count | Quality |
|----------|-------|---------|
| Layer Architecture | 5 | Excellent |
| Data Types | 8 | Good |
| Master/Outstation | 4 | Good |
| Operations | 6 | Good |
| Advanced Topics | 6 | Good |
| Reference | 6 | Good |

### Key Documents

| Document | Purpose | Notes |
|----------|---------|-------|
| 060-link-layer.md | DLL specification | Comprehensive |
| 070-transport-layer.md | TL specification | Comprehensive |
| 080-application-layer.md | AL specification | Good overview |
| 130-outstation.md | Outstation behavior | Detailed |
| 120-master.md | Master behavior | Detailed |
| 140-database.md | Database model | Good reference |
| 150-events.md | Event handling | Detailed |

---

## Key Discoveries

### 1. Layer Separation is Clean

The tamzrod/dnp3 library has clean layer separation:
- Each layer is in its own package
- Clear interfaces between layers
- Good encapsulation

### 2. Protocol Implementation is Solid

The implemented layers (DLL, TL, AL structures) follow the protocol specification correctly:
- Frame format matches IEEE 1815-2012
- CRC-16-DNP implementation is correct
- Fragmentation follows protocol rules
- Sequence number handling is correct

### 3. Missing Integration

The gap is **integration** - no glue between layers:
- No TCP transport to connect DLL to network
- No AL-to-TL integration (object encoding)
- No request/response flow
- No state machine integration

### 4. Documentation Quality

Excellent protocol documentation:
- Clear explanations
- Good diagrams
- Sequence diagrams for operations
- Common mistakes documented

---

## Protocol Insights

### TCP Port 20000

Standard DNP3 port for TCP:
```bash
# Master connects to this port
nc 192.168.1.100 20000
```

### Connection Sequence

```
1. TCP handshake (SYN, SYN-ACK, ACK)
2. Master sends RESET_LINK_STATIONS
3. Outstation responds ACK
4. Communication begins
```

### Frame Confirmation

TCP simplifies confirmation:
- TCP provides reliable delivery
- DNP3 confirmations may still be needed at AL level
- DLL FCB is often not used over TCP

### Fragmentation Example

For 500-byte APDU:
```
Max fragment data: 291 bytes
Required fragments: 2 (500/291 = 1.72 → 2)

Fragment 1: TLH=0x80, data[0:291]
Fragment 2: TLH=0x41, data[291:500]
```

---

## Protocol Anomalies

### 1. IIN Byte Order

The IIN structure in `application.go` uses bit flags:
```go
// IIN.1 first byte
AllStop    bool // bit 7
ByteOver   bool // bit 6
// ...

// IIN.2 second byte
TranAborted bool // bit 7
```

This matches the protocol specification.

### 2. Time Encoding

DNP3 time is milliseconds since 2000-01-01:
```go
epoch := time.Date(2000, 1, 1, 0, 0, 0, 0, time.UTC)
ms := t.Sub(epoch).Milliseconds()
```

### 3. Sequence Number Wrap

Application sequence: 4-bit (0-15, wrap to 0)
Transport sequence: 6-bit (0-63, wrap to 0)

---

## Conclusion

The tamzrod/dnp3 library has:
- **Excellent protocol understanding** (documentation)
- **Solid low-level implementation** (DLL, TL)
- **Good structural foundation** (AL structures)
- **Missing integration** (TCP transport, request flow)

The library is approximately **40% complete** for basic DNP3 communication.

---

*Notes created: 2026-07-25*
*Evidence reference: E001, E002*
