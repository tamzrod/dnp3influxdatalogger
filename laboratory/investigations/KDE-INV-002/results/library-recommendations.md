# Recommended Library Improvements

**Investigation**: KDE-INV-002
**Objective**: Document recommended improvements for tamzrod/dnp3
**Status**: Complete

---

## Priority Recommendations

### P0: Critical (Blocker)

#### 1. Implement TCP Transport Layer

**Current State**: `TransportHandler` interface defined but no implementation

**Recommendation**:
```go
// Add to internal/transport/tcp.go
package transport

type TCP struct {
    conn    net.Conn
    timeout time.Duration
}

func (t *TCP) Send(data []byte) error {
    return t.conn.SetWriteDeadline(time.Now().Add(t.timeout))
    _, err := t.conn.Write(data)
    return err
}

func (t *TCP) Receive() ([]byte, error) {
    // Read frame: 0x05 0x64 sync + length byte
    // Then read remaining bytes based on length
    // Include CRC validation
}

func (t *TCP) SetTimeout(ms int) {
    t.timeout = time.Duration(ms) * time.Millisecond
}
```

**Effort**: 2-3 days
**Priority**: CRITICAL

#### 2. Implement TCP Listener for Outstation

**Current State**: No listener implementation

**Recommendation**:
```go
// Add to internal/outstation/tcp.go
package outstation

type TCPListener struct {
    addr   string
    server *net.TCPListener
}

func (l *TCPListener) Listen() error {
    addr, _ := net.ResolveTCPAddr("tcp", l.addr)
    listener, err := net.ListenTCP("tcp", addr)
    if err != nil {
        return err
    }
    l.server = listener
    go l.acceptLoop()
    return nil
}

func (l *TCPListener) acceptLoop() {
    for {
        conn, err := l.server.AcceptTCP()
        if err != nil {
            continue
        }
        go handleConnection(conn)
    }
}
```

**Effort**: 2-3 days
**Priority**: CRITICAL

#### 3. Implement Basic Outstation

**Current State**: No outstation package

**Recommendation**: Create `internal/outstation/` package with:
- Outstation state machine
- Request handler
- Database interface
- Event detection
- Unsolicited response support

**Effort**: 2-3 weeks
**Priority**: CRITICAL

---

### P1: High Priority

#### 4. Add Object Encoding/Decoding

**Current State**: APDU structures exist, objects not encoded

**Recommendation**:
```go
// Add to internal/al/objects.go
package al

// ObjectHeader represents group, variation, qualifier
type ObjectHeader struct {
    Group      uint8
    Variation  uint8
    Qualifier  QualifierCode
}

// EncodeBinaryInput encodes a binary input point
func EncodeBinaryInput(value bool, quality uint8) []byte {
    // 1 byte: value (bit 0) + quality flags (bits 1-7)
    var b byte
    if value {
        b |= 0x01
    }
    b |= quality << 1
    return []byte{b}
}

// EncodeAnalogInput encodes an analog input point
func EncodeAnalogInput(value float64, variation uint8) []byte {
    switch variation {
    case 1: // 16-bit with flags
        return encodeInt16(value)
    case 2: // 32-bit with flags
        return encodeInt32(value)
    case 3: // Float with flags
        return encodeFloat32(value)
    case 5: // Double precision
        return encodeFloat64(value)
    }
}
```

**Effort**: 1-2 weeks
**Priority**: HIGH

#### 5. Add Connection Manager

**Current State**: No connection management

**Recommendation**:
```go
// Add to internal/master/connection.go
package master

type Connection struct {
    masterAddr   uint16
    outstationID uint16
    transport    Transport
    state        State
    reconnect    bool
    mu           sync.RWMutex
}

func (c *Connection) Connect(addr string) error {
    // TCP dial
    // Verify connection
    // Perform link reset
    // Transition to Initialized
}

func (c *Connection) Disconnect() error {
    // Close transport
    // Update state
}

func (c *Connection) Reconnect() error {
    // Reconnect with backoff
    // Verify connection
}
```

**Effort**: 3-5 days
**Priority**: HIGH

#### 6. Add Database Abstraction

**Current State**: No point storage

**Recommendation**:
```go
// Add to internal/outstation/database.go
package outstation

type Database interface {
    // Binary Inputs
    GetBinaryInput(index uint16) (BinaryInput, error)
    SetBinaryInput(index uint16, value BinaryInput)
    
    // Analog Inputs
    GetAnalogInput(index uint16) (AnalogInput, error)
    SetAnalogInput(index uint16, value AnalogInput)
    
    // Counters
    GetCounter(index uint16) (Counter, error)
    SetCounter(index uint16, value Counter)
    
    // Read all for class
    ReadClass(class uint8) []PointData
}

// Implementation with in-memory storage
type InMemoryDatabase struct {
    binaryInputs map[uint16]BinaryInput
    analogInputs map[uint16]AnalogInput
    counters     map[uint16]Counter
}
```

**Effort**: 1 week
**Priority**: HIGH

---

### P2: Medium Priority

#### 7. Add Event Detection System

**Current State**: No event detection

**Recommendation**:
```go
// Add to internal/outstation/events.go
package outstation

type EventDetector struct {
    deadbands map[uint16]float64  // Analog deadbands
    onChange  chan<- Event
}

func (d *EventDetector) CheckBinary(index uint16, oldVal, newVal bool) *BinaryEvent {
    if oldVal != newVal {
        return &BinaryEvent{
            Index:   index,
            Value:   newVal,
            Time:    time.Now(),
            Quality: ONLINE,
        }
    }
    return nil
}

func (d *EventDetector) CheckAnalog(index uint16, oldVal, newVal float64) *AnalogEvent {
    deadband := d.deadbands[index]
    if math.Abs(newVal-oldVal) > deadband {
        return &AnalogEvent{
            Index:    index,
            Value:    newVal,
            Time:     time.Now(),
            Quality:  ONLINE,
            Deadband: deadband,
        }
    }
    return nil
}
```

**Effort**: 1 week
**Priority**: MEDIUM

#### 8. Add Polling Scheduler

**Current State**: Manual polling only

**Recommendation**:
```go
// Add to internal/master/scheduler.go
package master

type Scheduler struct {
    master   *Master
    polls    map[uint16]*PollConfig
    stopCh   chan struct{}
}

type PollConfig struct {
    PollType  PollType
    Interval  time.Duration
    NextRun   time.Time
}

func (s *Scheduler) AddPoll(outstationID uint16, pollType PollType, interval time.Duration) {
    s.polls[outstationID] = &PollConfig{
        PollType: pollType,
        Interval: interval,
        NextRun:  time.Now(),
    }
}

func (s *Scheduler) Run() {
    ticker := time.NewTicker(time.Second)
    for {
        select {
        case <-ticker.C:
            s.checkAndPoll()
        case <-s.stopCh:
            ticker.Stop()
            return
        }
    }
}
```

**Effort**: 3-5 days
**Priority**: MEDIUM

---

### P3: Low Priority

#### 9. Add Logging Framework

**Recommendation**:
```go
// Add structured logging
type Logger interface {
    Debug(msg string, args ...interface{})
    Info(msg string, args ...interface{})
    Warn(msg string, args ...interface{})
    Error(msg string, args ...interface{})
}
```

#### 10. Add Metrics

**Recommendation**:
```go
// Add operational metrics
type Metrics struct {
    PacketsSent    counter
    PacketsRecv    counter
    Errors         counter
    ResponseTime   histogram
}
```

---

## Architecture Recommendations

### 1. Clear Package Boundaries

```
internal/
├── al/           # Application layer (APDU, objects)
├── tl/           # Transport layer (fragmentation)
├── dll/          # Data link layer (frames, CRC)
├── master/       # Master station logic
├── outstation/   # Outstation logic (NEW)
└── transport/    # Network transport (NEW)
```

### 2. Interface-Based Design

```go
// Define interfaces in separate package
package dnp3

type Master interface {
    Dial(network, addr string) error
    Disconnect() error
    Read(outstationID uint16, objects []ObjectSpec) (*Response, error)
    Write(outstationID uint16, objects []PointData) error
    Operate(outstationID uint16, control ControlRequest) error
    EnableUnsolicited(outstationID uint16) error
}

type Outstation interface {
    Listen(addr string) error
    SetDatabase(db Database)
    EnableUnsolicited(class Class) error
}
```

### 3. Separate Configuration

```go
// Configuration package
type MasterConfig struct {
    Address      uint16
    Timeout      time.Duration
    Retries      int
    TLSConfig    *tls.Config  // Optional TLS
}

type OutstationConfig struct {
    Address         uint16
    DatabaseSize    DatabaseSize
    EventBufferSize int
}
```

---

## Code Quality Recommendations

### 1. Add Error Types

```go
// Add specific error types
var (
    ErrConnectionFailed = errors.New("connection failed")
    ErrTimeout          = errors.New("operation timeout")
    ErrFrameCRC         = errors.New("frame CRC mismatch")
    ErrInvalidResponse  = errors.New("invalid response")
    ErrNotConnected     = errors.New("not connected")
)
```

### 2. Add Context Support

```go
// Support context.Context for cancellation
func (m *Master) Read(ctx context.Context, outstationID uint16, objects []ObjectSpec) (*Response, error) {
    // Use ctx.Done() for cancellation
    // Use ctx.Timeout() for timeout
}
```

### 3. Add Unit Tests

```bash
# Target coverage
internal/al/     # 90%+
internal/tl/     # 90%+
internal/dll/    # 90%+
internal/master/ # 80%+
```

### 4. Add Integration Tests

```bash
# With actual TCP
# Against reference implementation
test/
├── unit/        # Unit tests
└── integration/ # Network tests
```

---

## Documentation Recommendations

### 1. API Documentation

```bash
# Generate with godoc
godoc -http=:8080
```

### 2. Usage Examples

```bash
examples/
├── master-read/      # Basic read
├── master-control/   # Control operation
├── outstation-basic/ # Basic outstation
└── outstation-events/ # Event generation
```

### 3. Protocol Reference

Add code examples for:
- Building requests
- Parsing responses
- Error handling
- Timeout handling

---

## Testing Recommendations

### 1. Protocol Conformance

Test against reference implementations:
- opendnp3
- QTester
- Wireshark dissector validation

### 2. Fuzz Testing

```go
// Fuzz test for frame decoding
func FuzzFrameDecode(f *testing.F) {
    f.Fuzz(func(t *testing.T, data []byte) {
        frame, err := frame.Decode(data)
        if err != nil {
            return
        }
        // Verify frame is valid
    })
}
```

### 3. Performance Testing

```go
// Benchmark fragmentation
func BenchmarkFragmentize(b *testing.B) {
    f := NewFragmenter()
    data := make([]byte, 10000)
    
    for i := 0; i < b.N; i++ {
        f.Fragmentize(data)
    }
}
```

---

## Summary

| Priority | Items | Total Effort |
|----------|-------|--------------|
| P0 (Critical) | 3 | 3-4 weeks |
| P1 (High) | 3 | 2-3 weeks |
| P2 (Medium) | 2 | 1-2 weeks |
| P3 (Low) | 2 | 1 week |

**Total estimated effort**: 7-10 weeks for basic functionality

---

*Document created: 2026-07-25*
*Recommendation source: Investigation findings*
