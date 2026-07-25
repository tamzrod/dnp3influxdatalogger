# Outstation Startup Sequence

**Investigation**: KDE-INV-002
**Objective**: Document minimum Outstation initialization and operation
**Status**: Not implemented - no Outstation code exists in tamzrod/dnp3

---

## Outstation Overview

**Finding**: The tamzrod/dnp3 library contains NO Outstation implementation.

From protocol documentation (`docs/protocol/dnp3/130-outstation.md`):

> An Outstation (also called RTU, IED, or Remote Device) is a field device that collects data, responds to master requests, and executes control commands.

### What is Missing

| Component | Status | Evidence |
|-----------|--------|----------|
| Outstation package | ❌ Not implemented | No `internal/outstation/` directory |
| Database abstraction | ❌ Not implemented | No point storage |
| Event generation | ❌ Not implemented | No event detection |
| Unsolicited responses | ❌ Not implemented | No push mechanism |
| Control handling | ❌ Not implemented | No control execution |

---

## Expected Outstation Components

Based on protocol documentation and Master analysis, Outstation should have:

```
┌─────────────────────────────────────────────────────────────────┐
│                    OUTSTATION COMPONENTS                           │
├─────────────────────────────────────────────────────────────────┤
│                                                                  │
│  ┌──────────────────────────────────────────────────────────────┐│
│  │                    Transport Layer                            ││
│  │  - TCP listener                                               ││
│  │  - Serial interface                                          ││
│  │  - Connection state machine                                   ││
│  └──────────────────────────────────────────────────────────────┘│
│                              │                                  │
│                              ▼                                  │
│  ┌──────────────────────────────────────────────────────────────┐│
│  │                    Data Link Layer                            ││
│  │  - Frame encoding/decoding                                    ││
│  │  - CRC validation                                             ││
│  │  - Address validation                                         ││
│  │  - FCB state tracking                                         ││
│  └──────────────────────────────────────────────────────────────┘│
│                              │                                  │
│                              ▼                                  │
│  ┌──────────────────────────────────────────────────────────────┐│
│  │                    Transport Layer (reassembly)              ││
│  │  - Fragment reassembly                                       ││
│  │  - Sequence validation                                        ││
│  └──────────────────────────────────────────────────────────────┘│
│                              │                                  │
│                              ▼                                  │
│  ┌──────────────────────────────────────────────────────────────┐│
│  │                    Application Layer                          ││
│  │  - Request parsing                                            ││
│  │  - Response building                                          ││
│  │  - Object serialization                                       ││
│  └──────────────────────────────────────────────────────────────┘│
│                              │                                  │
│                              ▼                                  │
│  ┌──────────────────────────────────────────────────────────────┐│
│  │                    Database                                   ││
│  │  - Binary inputs (Group 1)                                   ││
│  │  - Analog inputs (Group 30)                                  ││
│  │  - Counters (Group 20)                                       ││
│  │  - Binary outputs (Group 10)                                 ││
│  │  - Analog outputs (Group 40)                                 ││
│  └──────────────────────────────────────────────────────────────┘│
│                              │                                  │
│                              ▼                                  │
│  ┌──────────────────────────────────────────────────────────────┐│
│  │                    Event System                               ││
│  │  - Event detection                                            ││
│  │  - Event buffers                                              ││
│  │  - Event classes                                              ││
│  └──────────────────────────────────────────────────────────────┘│
│                              │                                  │
│                              ▼                                  │
│  ┌──────────────────────────────────────────────────────────────┐│
│  │                    Control Handler                             ││
│  │  - SELECT handling                                             ││
│  │  - OPERATE execution                                           ││
│  │  - DIRECT OPERATE                                             ││
│  └──────────────────────────────────────────────────────────────┘│
│                                                                  │
└─────────────────────────────────────────────────────────────────┘
```

---

## Expected Startup Sequence

### 1. Power On

```go
func OutstationStartup() {
    // Initialize hardware abstraction
    InitHardware()
    
    // Load configuration
    LoadConfiguration()
}
```

### 2. Configuration

```go
type OutstationConfig struct {
    Address          uint16      // DNP3 address (1-65534)
    ProtocolVersion  uint16      // DNP3 version (typically 0x0003)
    MaxFragSize     uint16      // Maximum fragment size
    RxBufferSize    uint16      // Receive buffer size
    
    // Database configuration
    NumBinaryInputs   int
    NumAnalogInputs    int
    NumCounters        int
    NumBinaryOutputs   int
    NumAnalogOutputs   int
    
    // Event configuration
    EventBufferSize  int
    Deadbands        map[int]float64  // Index -> deadband
    EventClasses     map[int]int      // Index -> class (1,2,3)
    
    // Unsolicited configuration
    EnableUnsolicited bool
    UnsolicitedRetries int
    UnsolicitedTimeout int
}
```

### 3. Database Initialization

```go
func InitDatabase(config *OutstationConfig) *Database {
    db := &Database{
        binaryInputs:   make([]BinaryInput, config.NumBinaryInputs),
        analogInputs:   make([]AnalogInput, config.NumAnalogInputs),
        counters:       make([]Counter, config.NumCounters),
        binaryOutputs:  make([]BinaryOutputStatus, config.NumBinaryOutputs),
        analogOutputs:  make([]AnalogOutputStatus, config.NumAnalogOutputs),
    }
    
    // Initialize with default values
    for i := range db.binaryInputs {
        db.binaryInputs[i].Value = false
        db.binaryInputs[i].Quality = ONLINE
        db.binaryInputs[i].Class = 0  // Class 0 or event class
    }
    
    return db
}
```

### 4. Event Buffer Initialization

```go
func InitEventBuffers(config *OutstationConfig) *EventBuffers {
    return &EventBuffers{
        binaryEvents:   make([]BinaryEvent, 0, config.EventBufferSize),
        analogEvents:   make([]AnalogEvent, 0, config.EventBufferSize),
        counterEvents:  make([]CounterEvent, 0, config.EventBufferSize),
    }
}
```

### 5. Listen for Connection

```go
func StartListening(config *OutstationConfig) error {
    listener, err := net.Listen("tcp", fmt.Sprintf(":%d", 20000))
    if err != nil {
        return err
    }
    
    for {
        conn, err := listener.Accept()
        if err != nil {
            continue
        }
        go handleConnection(conn)
    }
}
```

### 6. Wait for Link Reset

```go
func handleConnection(conn net.Conn) {
    // State: WaitingForReset
    for {
        frame, err := ReadFrame(conn)
        if err != nil {
            conn.Close()
            return
        }
        
        if frame.IsResetLinkStations() {
            // Clear FCB state
            fcbState = 0
            // Send ACK
            SendAck(conn)
            // Transition to Operational
            state = Operational
            break
        }
    }
    
    // Operational loop
    for {
        handleOperational(conn)
    }
}
```

### 7. Operational Loop

```go
func handleOperational(conn net.Conn) {
    frame, err := ReadFrame(conn)
    if err != nil {
        conn.Close()
        return
    }
    
    switch frame.FunctionCode {
    case FuncRead:
        handleRead(conn, frame)
    case FuncWrite:
        handleWrite(conn, frame)
    case FuncSelect:
        handleSelect(conn, frame)
    case FuncOperate:
        handleOperate(conn, frame)
    case FuncDirectOperate:
        handleDirectOperate(conn, frame)
    case FuncEnableUnsolicited:
        handleEnableUnsolicited(conn, frame)
    case FuncDisableUnsolicited:
        handleDisableUnsolicited(conn, frame)
    }
}
```

---

## Data Types Required

### Binary Input (Group 1)

```go
type BinaryInput struct {
    Value   bool        // Current value (true/false)
    Quality uint8       // Quality flags
    Time    DNP3Time    // Timestamp
}

const (
    ONLINE         = 0x00
    RESTART        = 0x01
    COMM_LOST      = 0x02
    REMOTE_FORCED  = 0x04
    LOCAL_FORCED   = 0x08
    OVERRANGE      = 0x10
    REFERENCE_ERR  = 0x20
    RESERVED       = 0x40
    DISCONTINUITY  = 0x80
)
```

### Analog Input (Group 30)

```go
type AnalogInput struct {
    Value   float64     // Current value
    Quality uint8       // Quality flags
    Time    DNP3Time    // Timestamp
}

type DNP3Time struct {
    Milliseconds uint32  // Milliseconds since DNP3 epoch (2000-01-01)
    Days        uint16  // Days since DNP3 epoch
}
```

### Counter (Group 20)

```go
type Counter struct {
    Value   uint32      // Current count
    Quality uint8       // Quality flags
    Time    DNP3Time    // Timestamp
}
```

---

## Event Structure

### Event Detection

```go
func DetectBinaryChange(old, new bool, class int) *BinaryEvent {
    if old != new {
        return &BinaryEvent{
            Value:     new,
            Time:      GetCurrentTime(),
            Class:     class,
            Quality:   ONLINE,
        }
    }
    return nil
}

func DetectAnalogChange(old, new float64, deadband float64, class int) *AnalogEvent {
    change := math.Abs(new - old)
    if change > deadband {
        return &AnalogEvent{
            Value:     new,
            Time:      GetCurrentTime(),
            Class:     class,
            Quality:   ONLINE,
        }
    }
    return nil
}
```

---

## Function Code Handling

| Function Code | Name | Implementation Required |
|--------------|------|------------------------|
| 1 | CONFIRM | Yes - Application layer confirmation |
| 2 | READ | Yes - Return requested data |
| 3 | WRITE | Yes - Modify configuration |
| 4 | SELECT | Yes - Reserve for operate |
| 5 | OPERATE | Yes - Execute selected control |
| 6 | DIRECT_OPERATE | Yes - Execute without select |
| 7 | DIRECT_OPERATE_NO_ACK | Yes - Fire-and-forget |
| 14 | FREEZE | Yes - Freeze counters |
| 15 | FREEZE_NO_ACK | Yes - Freeze without response |
| 20 | ENABLE_UNSOLICITED | Yes - Enable event push |
| 21 | DISABLE_UNSOLICITED | Yes - Disable event push |
| 22 | ASSIGN_CLASS | Yes - Assign event classes |
| 30-33 | TIME_SYNC | Yes - Time synchronization |
| 41 | DELAY_MEASURE | Yes - Measure link delay |

---

## Startup Checklist

| Step | Component | Status | Notes |
|------|-----------|--------|-------|
| 1 | Config loading | ❌ Missing | Need OutstationConfig |
| 2 | Database init | ❌ Missing | No point storage |
| 3 | Event buffers | ❌ Missing | No event storage |
| 4 | TCP listener | ❌ Missing | No network listening |
| 5 | Frame handler | ❌ Missing | Can reuse DLL package |
| 6 | Request parser | ❌ Missing | No AL request handling |
| 7 | Response builder | ❌ Missing | No AL response building |
| 8 | Event detection | ❌ Missing | No change detection |
| 9 | Unsolicited | ❌ Missing | No push mechanism |
| 10 | Control handler | ❌ Missing | No control execution |
| 11 | Time sync | ❌ Missing | No clock management |

**Overall Status**: 0/11 implemented

---

## Conclusion

The tamzrod/dnp3 library is **completely missing** the Outstation implementation. This is a critical gap that prevents any Master-Outstation communication testing.

**Priority recommendation**: Implement basic Outstation before any Master enhancements, as communication cannot be established without a peer.

---

*Document created: 2026-07-25*
*Evidence reference: E004*
