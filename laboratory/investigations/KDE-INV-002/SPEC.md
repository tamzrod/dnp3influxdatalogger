# SPEC.md - KDE-INV-002 Specification

**Investigation**: KDE-INV-002: DNP3 Master–Outstation Communication Foundation

---

## Specification

### Purpose

Establish the minimum working DNP3 communication path using the under-development tamzrod/dnp3 library to discover required functionality.

### Investigation Type

Evidence-Based Investigation (KDE Framework)

### Scope

1. Minimal DNP3 Outstation creation
2. Minimal DNP3 Master creation
3. TCP communication establishment
4. Library capability assessment
5. InfluxDB readiness analysis

### Constraints

- Do not optimize architecture
- Do not introduce unrelated features
- Prefer learning over coding
- Document before implementing

### Deliverables

1. Investigation Report
2. Communication Sequence Diagram
3. Master Startup Sequence
4. Outstation Startup Sequence
5. Packet Flow Summary
6. Library Capability Matrix
7. Missing Feature Register
8. Library Recommendations
9. Application Recommendations
10. Next Investigation Proposal

---

## Acceptance Criteria

### Must Complete

- [x] Create isolated investigation environment
- [x] Explore tamzrod/dnp3 library
- [x] Document Master requirements
- [x] Document Outstation requirements
- [x] Identify missing capabilities
- [x] Produce all 10 deliverables
- [x] Create evidence files

### Should Complete

- [ ] Establish actual TCP communication (blocked by library gaps)
- [ ] Create working packet capture (blocked by no communication)

### Could Complete

- [ ] Test against reference implementation
- [ ] Create Docker-based test environment

---

## Technical Requirements

### Environment

- Go 1.21+
- Docker (for simulators)
- Access to tamzrod/dnp3 library
- Access to tamzrod/dnp3influxdatalogger repository

### Dependencies

- tamzrod/dnp3 (current state)
- Reference DNP3 implementation (opendnp3) for validation

---

## Success Criteria

### Primary Success

All 10 deliverables created with:
- Evidence-based conclusions
- Clear recommendations
- Actionable next steps

### Secondary Success

Understanding of:
- DNP3 protocol fundamentals
- tamzrod/dnp3 library state
- Minimum implementation requirements
- Integration challenges

---

## Status

**Status**: COMPLETE (Investigation phase)

**Next**: Await approval before promoting any experimental code

---

*Specification created: 2026-07-25*
