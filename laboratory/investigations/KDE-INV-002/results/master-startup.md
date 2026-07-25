# Master Startup Sequence

**Investigation**: KDE-INV-002
**Objective**: Document minimum Master initialization and operation
**Status**: Partially validated (transport layer missing)

---

## Master Startup Overview

Based on analysis of `internal/master/master.go` and protocol documentation:

```
┌─────────────────────────────────────────────────────────────────┐
│                    MASTER STARTUP SEQUENCE                        │
├─────────────────────────────────────────────────────────────────┤
│                                                                  │
│  1. Configuration                                                │
│     ├── Set master address (0xFFFF broadcast, or specific)      │
│     ├── Configure timeout (default: 5000ms)                      │
│     ├── Set max retries (default: 3)                            │
│     └── Set retry delay (default: 100ms)                        │
│                                                                  │
│  2. Initialization                                              │
│     ├── Create Master instance                                   │
│     ├── Set transport handler (TCP/Serial)                       │
│     └── Set error handler (optional)                             │
│                                                                  │
│  3. Connection                                                   │
│     ├── Establish TCP connection                                 │
│     ├── Verify connection                                        │
│     └── Transition to Connected state                           │
│                                                                  │
│  4. Link Reset                                                  │
│     ├── Send RESET_LINK_STATIONS                                │
│     ├── Wait for ACK                                             │
│     └── Transition to Initialized state                         │
│                                                                  │
│  5. Operational                                                  │
│     ├── Register outstations                                     │
│     ├── Enable unsolicited (if needed)                          │
│     ├── Start polling loop                                      │
│     └── Handle responses and events                              │
│                                                                  │
└─────────────────────────────────────────────────────────────────┘
```

---

## Code Analysis: Master Implementation

### Source: `internal/master/master.go`

```go
// Config holds master configuration.
type Config struct {
    MasterAddress uint16   // This master's address
    Timeout      int      // Response timeout in milliseconds
    MaxRetries   int      // Maximum retry attempts
    RetryDelay   int      // Delay between retries in milliseconds
}

// Master States
const (
    StateDisconnected State = iota
    StateConnecting
    StateConnected
    StateInitialized
    StateActive
    StateError
)
```

### Issues Identified

| Issue | Line | Description |
|-------|------|-------------|
| No TCP transport | 160 | TransportHandler interface defined but no implementation |
| No Connect method body | 237-244 | `Connect()` doesn't actually establish TCP |
| No polling loop | N/A | `Poll()` exists but no automatic polling |
| No outstation DB | N/A | Outstations tracked but no data storage |

---

## Minimal Master Implementation (Theoretical)

```go
package main

import (
    "fmt"
    "net"
    "time"
    
    "dnp3/internal/master"
    "dnp3/internal/dll/frame"
    "dnp3/internal/al"
    "dnp3/internal/tl"
)

type TCPTransport struct {
    conn net.Conn
}

func (t *TCPTransport) Send(data []byte) error {
    return nil // TODO
}

func (t *TCPTransport) Receive() ([]byte, error) {
    return nil // TODO
}

func (t *TCPTransport) SetTimeout(ms int) {
    // TODO
}

func main() {
    // 1. Configuration
    config := master.DefaultConfig()
    config.Timeout = 5000
    config.MaxRetries = 3
    
    // 2. Create Master
    m := master.NewMaster(config)
    
    // 3. Set transport (TCP - NOT IMPLEMENTED)
    // transport := NewTCPTransport("192.168.1.100:20000")
    // m.SetTransport(transport)
    
    // 4. Set error handler
    m.SetErrorHandler(func(err error, ctx string) {
        fmt.Printf("Error in %s: %v\n", ctx, err)
    })
    
    // 5. Add outstation
    outstation := m.AddOutstation(1024, "RTU-001")
    
    // 6. Connect (BROKEN - no actual TCP)
    if err := m.Connect(); err != nil {
        fmt.Printf("Connect failed: %v\n", err)
        return
    }
    
    // 7. Initialize (BROKEN - no link reset)
    if err := m.Initialize(); err != nil {
        fmt.Printf("Initialize failed: %v\n", err)
        return
    }
    
    // 8. Enable unsolicited (BROKEN)
    m.EnableUnsolicited(1024)
    
    // 9. Poll (BROKEN - no transport)
    for {
        m.Poll(1024, master.PollIntegrity)
        time.Sleep(10 * time.Second)
    }
}
```

---

## Required Components (Missing)

### 1. TCP Transport Layer

**Priority**: Critical

```go
// Required interface (from master.go:160)
type TransportHandler interface {
    Send(data []byte) error
    Receive() ([]byte, error)
    SetTimeout(ms int)
}

// Missing implementation
type TCPTransport struct {
    conn net.Conn
    // - Connection establishment
    // - Data framing
    // - Timeout handling
    // - Keepalive
}
```

### 2. Connection Manager

**Priority**: High

```go
// Required functionality
type ConnectionManager struct {
    masterAddr  string
    outstationAddr string
    reconnect   bool
    reconnectDelay time.Duration
    maxReconnectAttempts int
}
```

### 3. Polling Scheduler

**Priority**: High

```go
// Required functionality
type PollingScheduler struct {
    polls    map[uint16]*PollConfig
    ticker   *time.Ticker
    running  bool
}

type PollConfig struct {
    OutstationID uint16
    PollType    master.PollType
    Interval    time.Duration
}
```

---

## State Machine

```
                    ┌─────────────────┐
                    │  Disconnected   │
                    └────────┬────────┘
                             │ Connect()
                             ▼
                    ┌─────────────────┐
              ┌────►│   Connecting    │◄────┐
              │     └────────┬────────┘     │
              │              │ Success     │ Error
              │              ▼             │
              │     ┌─────────────────┐     │
              │     │   Connected     │     │
              │     └────────┬────────┘     │
              │              │ Initialize()│
              │              ▼             │
              │     ┌─────────────────┐     │
              │     │  Initialized    │─────┤
              │     └────────┬────────┘     │
              │              │ Start()     │
              │              ▼             │
              │     ┌─────────────────┐     │
              │     │    Active       │     │
              │     └────────┬────────┘     │
              │              │             │
              │              │ Poll/      │
              │              │ Operate    │
              │              ▼             │
              │     ┌─────────────────┐     │
              └─────│     Error       │
                    └─────────────────┘
                             │ Reconnect
                             ▼
```

---

## Startup Checklist

| Step | Component | Status | Notes |
|------|-----------|--------|-------|
| 1 | Config | ✅ Done | Config struct defined |
| 2 | Master instance | ✅ Done | `NewMaster()` exists |
| 3 | Transport handler | ❌ Missing | No TCP implementation |
| 4 | TCP connection | ❌ Missing | Cannot establish |
| 5 | Link reset | ❌ Missing | No frame-level handling |
| 6 | Outstation registry | ⚠️ Partial | Only in-memory map |
| 7 | Polling | ⚠️ Partial | Manual only, no scheduler |
| 8 | Response handling | ⚠️ Partial | Basic parsing only |
| 9 | Error handling | ⚠️ Partial | Callback defined |
| 10 | Reconnect | ❌ Missing | Not implemented |

---

## Minimum Working Master Requirements

To achieve "minimum working Master":

1. **TCP Transport** - Establish TCP connection
2. **Frame Encoding** - Build DLL frames with sync bytes, CRC
3. **Frame Decoding** - Parse incoming DLL frames
4. **APDU Building** - Construct READ requests
5. **APDU Parsing** - Parse responses
6. **Retry Logic** - Handle timeouts (exists but untested)
7. **State Management** - Track connection state

Current library: **2/7 complete**

---

## Conclusion

The Master implementation in tamzrod/dnp3 provides the logical framework but lacks the critical TCP transport layer. The state machine, configuration, and polling logic are defined but cannot function without actual network connectivity.

**Priority recommendation**: Implement TCP transport before any other Master enhancements.

---

*Document created: 2026-07-25*
*Evidence reference: E003*
