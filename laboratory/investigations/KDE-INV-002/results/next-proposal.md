# Next Investigation Proposal

**Investigation**: KDE-INV-002
**Objective**: Propose next steps for DNP3 communication development
**Status**: Complete

---

## Summary of KDE-INV-002

KDE-INV-002 established the foundation for DNP3 Master-Outstation communication using the tamzrod/dnp3 library. Key findings:

| Finding | Impact |
|---------|--------|
| Library lacks TCP transport | Cannot establish communication |
| No Outstation implementation | No peer device to test |
| Object encoding missing | Cannot parse DNP3 data |
| Well-documented protocol | Good foundation for implementation |

### Deliverables Completed

1. ✅ Investigation Report (this document chain)
2. ✅ Communication Sequence Diagram
3. ✅ Master Startup Sequence
4. ✅ Outstation Startup Sequence
5. ✅ Packet Flow Summary
6. ✅ Library Capability Matrix
7. ✅ Missing Feature Register
8. ✅ Library Recommendations
9. ✅ Application Recommendations
10. ✅ Next Investigation Proposal

---

## Recommended Next Investigations

### Option A: TCP Transport Implementation (Recommended)

**Title**: KDE-INV-003: TCP Transport Layer Implementation

**Objective**: Implement TCP transport for tamzrod/dnp3 Master and Outstation

**Scope**:
1. TCP client for Master
2. TCP listener for Outstation
3. Frame-level TCP handling
4. Basic connection management

**Deliverables**:
- `internal/transport/tcp.go` - TCP transport
- `internal/outstation/tcp.go` - TCP listener
- Basic integration test with reference implementation
- Documentation

**Effort**: 2-3 weeks
**Prerequisite**: None
**Priority**: CRITICAL

**Rationale**: This unblocks all further DNP3 communication testing.

---

### Option B: Reference Implementation Testing

**Title**: KDE-INV-003: Reference Implementation Validation

**Objective**: Validate tamzrod/dnp3 against opendnp3 reference implementation

**Scope**:
1. Set up opendnp3 outstation simulator
2. Test Master-to-Reference communication
3. Capture and analyze packet flow
4. Identify protocol compliance issues

**Deliverables**:
- Working Master-Reference communication
- Packet captures (Wireshark format)
- Compliance test results
- Gap analysis

**Effort**: 1-2 weeks
**Prerequisite**: Option A or use existing opendnp3
**Priority**: HIGH

**Rationale**: Validates protocol implementation before building own outstation.

---

### Option C: Outstation Implementation

**Title**: KDE-INV-003: Basic Outstation Implementation

**Objective**: Implement minimum viable Outstation in tamzrod/dnp3

**Scope**:
1. Outstation package structure
2. Database abstraction
3. Request handler (READ, WRITE, SELECT, OPERATE)
4. Response builder
5. TCP listener integration

**Deliverables**:
- `internal/outstation/` package
- Minimum database implementation
- Basic READ/WRITE support
- Integration test with Master

**Effort**: 2-3 weeks
**Prerequisite**: Option A
**Priority**: HIGH

**Rationale**: Own outstation enables complete control over testing.

---

### Option D: Object Encoding Investigation

**Title**: KDE-INV-003: DNP3 Object Encoding Deep Dive

**Objective**: Investigate and implement DNP3 object encoding/decoding

**Scope**:
1. Analyze IEEE 1815-2012 object specifications
2. Implement common object groups (1, 2, 20, 30, 32)
3. Implement variation handling
4. Add unit tests

**Deliverables**:
- `internal/al/objects.go`
- Unit tests for all implemented objects
- Documentation of encoding format

**Effort**: 1-2 weeks
**Prerequisite**: None
**Priority**: MEDIUM

**Rationale**: Required for any data parsing/producing.

---

## Decision Matrix

| Option | Impact | Effort | Risk | Recommendation |
|--------|--------|--------|------|----------------|
| A: TCP Transport | Unblocks all | Medium | Low | **Recommended** |
| B: Reference Testing | Validates | Low | Low | Parallel with A |
| C: Outstation | Complete | High | Medium | After A |
| D: Object Encoding | Required | Low | Low | Parallel with A |

---

## Recommended Path Forward

```
Week 1-2: Option A (TCP Transport)
    │
    ├── TCP client for Master
    ├── TCP listener for Outstation
    └── Basic connection handling
    
Week 3-4: Option D (Object Encoding)
    │
    ├── Binary input encoding
    ├── Analog input encoding
    ├── Counter encoding
    └── Unit tests

Week 5-6: Option B (Reference Testing)
    │
    ├── Set up opendnp3 simulator
    ├── Test Master-Reference
    ├── Capture packets
    └── Validate compliance

Week 7-8: Option C (Outstation)
    │
    ├── Outstation package
    ├── Database abstraction
    ├── Request handling
    └── Integration test
```

---

## Investigation Proposal: KDE-INV-003

### Title: TCP Transport Layer Implementation

### Hypothesis

The tamzrod/dnp3 library can establish TCP connections for DNP3 Master-Outstation communication once TCP transport is implemented.

### Approach

1. **Design Phase**
   - Analyze `TransportHandler` interface requirements
   - Design TCP client and listener
   - Define connection state management

2. **Implementation Phase**
   - Implement `TCPClient` for Master
   - Implement `TCPListener` for Outstation
   - Add connection state machine
   - Add error handling

3. **Testing Phase**
   - Unit tests for transport layer
   - Integration test with opendnp3
   - Packet capture analysis

4. **Documentation Phase**
   - API documentation
   - Usage examples
   - Error handling guide

### Success Criteria

| Criterion | Metric |
|-----------|--------|
| TCP Client | Can connect to reference outstation |
| TCP Listener | Can accept connections |
| Frame Handling | Can send/receive complete frames |
| Error Handling | Graceful disconnect handling |
| Tests | >80% code coverage |

### Risks and Mitigations

| Risk | Probability | Impact | Mitigation |
|------|-------------|--------|------------|
| Socket blocking | Medium | Medium | Use non-blocking I/O |
| Connection timeout | Medium | Low | Configurable timeout |
| Memory leaks | Low | High | Use connection pooling |
| Protocol errors | Low | Medium | CRC validation |

### Required Resources

- Go 1.21+
- opendnp3 or qTester for reference testing
- Wireshark for packet capture
- 2-3 weeks of development time

### Stakeholders

- tamzrod (library maintainer)
- Application developers
- SCADA integrators

---

## Alternative: Immediate Application Testing

If the goal is to test the application (not the library):

### Use opendnp3 as Temporary Library

```go
// Temporary dependency
import "github.com/StackRox/opendnp3"

// Wrapper interface
type DNP3Master interface {
    Connect() error
    Read(objects []ObjectSpec) (*Response, error)
    EnableUnsolicited() error
}

// opendnp3 implementation
type OpenDNP3Master struct {
    client *opendnp3.Master
}

func (m *OpenDNP3Master) Connect() error {
    // Use opendnp3
}
```

**Pros**:
- Immediate functionality
- Proven implementation
- Focus on application logic

**Cons**:
- Dependency on external library
- May need to rewrite when tamzrod/dnp3 matures
- Less control over implementation

---

## Conclusion

The recommended path forward:

1. **Immediate**: Proceed with **Option A** (TCP Transport) to unblock library development
2. **Parallel**: Begin **Option D** (Object Encoding) as it has no dependencies
3. **Short-term**: Complete **Option B** (Reference Testing) to validate
4. **Medium-term**: Implement **Option C** (Outstation) for complete control

The investigation should wait for library improvements before significant application development.

---

*Proposal created: 2026-07-25*
*Investigation KDE-INV-002 completion*
