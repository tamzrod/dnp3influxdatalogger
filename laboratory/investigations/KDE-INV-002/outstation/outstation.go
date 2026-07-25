// Experimental Outstation Implementation
// This is a STUB for experimentation only - NOT PRODUCTION CODE
//
// KDE-INV-002: DNP3 Master-Outstation Communication Foundation
// This file demonstrates the minimum Outstation implementation using tamzrod/dnp3

package main

import (
	"fmt"
	"log"
	"net"
	"time"

	"dnp3/internal/dll/frame"
	"dnp3/internal/tl"
)

// Database - STUB implementation
type Database struct {
	binaryInputs map[uint16]bool
	analogInputs map[uint16]float64
	counters     map[uint16]uint32
}

func NewDatabase() *Database {
	return &Database{
		binaryInputs: make(map[uint16]bool),
		analogInputs: make(map[uint16]float64),
		counters:     make(map[uint16]uint32),
	}
}

func (db *Database) SetBinary(index uint16, value bool) {
	db.binaryInputs[index] = value
}

func (db *Database) GetBinary(index uint16) bool {
	if v, ok := db.binaryInputs[index]; ok {
		return v
	}
	return false
}

func (db *Database) SetAnalog(index uint16, value float64) {
	db.analogInputs[index] = value
}

func (db *Database) GetAnalog(index uint16) float64 {
	if v, ok := db.analogInputs[index]; ok {
		return v
	}
	return 0
}

// Outstation - STUB implementation
type Outstation struct {
	address   uint16
	listener  *net.TCPListener
	db        *Database
	fcb       bool // Frame count bit
	connected bool
}

func NewOutstation(address uint16) *Outstation {
	return &Outstation{
		address: address,
		db:     NewDatabase(),
		fcb:    false,
	}
}

func (o *Outstation) Listen(port int) error {
	addr := fmt.Sprintf(":%d", port)
	tcpAddr, err := net.ResolveTCPAddr("tcp", addr)
	if err != nil {
		return err
	}
	
	listener, err := net.ListenTCP("tcp", tcpAddr)
	if err != nil {
		return err
	}
	
	o.listener = listener
	fmt.Printf("Outstation listening on port %d\n", port)
	return nil
}

func (o *Outstation) HandleConnection(conn *net.TCPConn) {
	fmt.Println("Connection accepted")
	o.connected = true
	o.fcb = false
	
	defer conn.Close()
	
	for o.connected {
		// Read frame
		f, err := o.readFrame(conn)
		if err != nil {
			log.Printf("Read error: %v", err)
			return
		}
		
		// Process frame
		err = o.processFrame(conn, f)
		if err != nil {
			log.Printf("Process error: %v", err)
			return
		}
	}
}

func (o *Outstation) readFrame(conn *net.TCPConn) (*frame.Frame, error) {
	// Read sync bytes + length
	header := make([]byte, 4)
	conn.SetReadDeadline(time.Now().Add(5 * time.Second))
	
	_, err := conn.Read(header)
	if err != nil {
		return nil, err
	}
	
	// Verify sync
	if header[0] != 0x05 || header[1] != 0x64 {
		return nil, fmt.Errorf("invalid sync: %02X %02X", header[0], header[1])
	}
	
	// Get length
	length := int(header[2])
	
	// Read remaining
	remaining := make([]byte, length)
	_, err = conn.Read(remaining)
	if err != nil {
		return nil, err
	}
	
	// Combine
	fullFrame := append(header, remaining...)
	
	return frame.Decode(fullFrame)
}

func (o *Outstation) processFrame(conn *net.TCPConn, f *frame.Frame) error {
	fmt.Printf("Received: %s\n", f.String())
	
	// Check if for us
	if f.DestAddr != o.address && f.DestAddr != 0xFFFF {
		return nil // Not for us
	}
	
	// Handle based on function code
	switch f.Control.FuncCode {
	case 0: // RESET_LINK_STATIONS
		return o.handleReset(conn, f)
	case 1: // RESET_LINK_STATUS
		return o.handleResetStatus(conn, f)
	case 3: // RETURN_LINK_STATUS
		return o.handleLinkStatus(conn, f)
	case 4: // CONFIRMED_USER_DATA
		return o.handleUserData(conn, f)
	default:
		return o.sendNack(conn, f)
	}
}

func (o *Outstation) handleReset(conn *net.TCPConn, f *frame.Frame) error {
	fmt.Println("  -> RESET_LINK_STATIONS")
	
	// Clear FCB
	o.fcb = false
	
	// Send ACK
	resp := &frame.Frame{
		Control: frame.Control{
			DIR:       false,
			PRM:       false,
			FCB:       false,
			FCV:       false,
			DFC:       false,
			FuncCode:  0, // ACK
		},
		DestAddr: f.SrcAddr,
		SrcAddr:  o.address,
	}
	
	return o.sendFrame(conn, resp)
}

func (o *Outstation) handleResetStatus(conn *net.TCPConn, f *frame.Frame) error {
	fmt.Println("  -> RESET_LINK_STATUS")
	
	// Send ACK
	resp := &frame.Frame{
		Control: frame.Control{
			DIR:       false,
			PRM:       false,
			FCB:       false,
			FCV:       false,
			DFC:       false,
			FuncCode:  0, // ACK
		},
		DestAddr: f.SrcAddr,
		SrcAddr:  o.address,
	}
	
	return o.sendFrame(conn, resp)
}

func (o *Outstation) handleLinkStatus(conn *net.TCPConn, f *frame.Frame) error {
	fmt.Println("  -> RETURN_LINK_STATUS")
	
	// Send LINK_STATUS
	resp := &frame.Frame{
		Control: frame.Control{
			DIR:       false,
			PRM:       false,
			FCB:       false,
			FCV:       false,
			DFC:       false,
			FuncCode:  2, // LINK_STATUS
		},
		DestAddr: f.SrcAddr,
		SrcAddr:  o.address,
	}
	
	return o.sendFrame(conn, resp)
}

func (o *Outstation) handleUserData(conn *net.TCPConn, f *frame.Frame) error {
	fmt.Println("  -> CONFIRMED_USER_DATA")
	
	// Reassemble transport fragments
	reassembler := tl.NewReassembler()
	
	for _, b := range f.Data {
		frag, err := tl.DecodeFragment([]byte{b})
		if err != nil {
			continue
		}
		
		reassembler.Push(frag)
		if reassembler.IsComplete() {
			break
		}
	}
	
	if !reassembler.IsComplete() {
		return fmt.Errorf("incomplete message")
	}
	
	// Parse APDU
	data := reassembler.(*tl.Reassembler).BufferLen()
	_ = data // We have the reassembled data
	
	// Echo FCB
	o.fcb = !o.fcb
	
	// Send ACK
	resp := &frame.Frame{
		Control: frame.Control{
			DIR:       false,
			PRM:       false,
			FCB:       o.fcb,
			FCV:       true,
			DFC:       false,
			FuncCode:  0, // ACK
		},
		DestAddr: f.SrcAddr,
		SrcAddr:  o.address,
	}
	
	return o.sendFrame(conn, resp)
}

func (o *Outstation) sendNack(conn *net.TCPConn, f *frame.Frame) error {
	resp := &frame.Frame{
		Control: frame.Control{
			DIR:       false,
			PRM:       false,
			FCB:       false,
			FCV:       false,
			DFC:       true, // Busy
			FuncCode:  1,    // NACK
		},
		DestAddr: f.SrcAddr,
		SrcAddr:  o.address,
	}
	
	return o.sendFrame(conn, resp)
}

func (o *Outstation) sendFrame(conn *net.TCPConn, f *frame.Frame) error {
	data, err := frame.Encode(f)
	if err != nil {
		return err
	}
	
	conn.SetWriteDeadline(time.Now().Add(5 * time.Second))
	_, err = conn.Write(data)
	if err != nil {
		return err
	}
	
	fmt.Printf("Sent: %s\n", f.String())
	return nil
}

func (o *Outstation) Run() error {
	for {
		conn, err := o.listener.AcceptTCP()
		if err != nil {
			return err
		}
		
		go o.HandleConnection(conn)
	}
}

func main() {
	fmt.Println("=== DNP3 Outstation Experimental Implementation ===")
	fmt.Println()
	
	// Configuration
	outstationAddr := uint16(1024)
	port := 20000
	
	fmt.Printf("Outstation Address: %d\n", outstationAddr)
	fmt.Printf("Port: %d\n", port)
	fmt.Println()
	
	// Create Outstation
	outstation := NewOutstation(outstationAddr)
	
	// Initialize database with sample data
	outstation.db.SetBinary(0, true)
	outstation.db.SetBinary(1, false)
	outstation.db.SetAnalog(0, 120.5)
	outstation.db.SetAnalog(1, 60.3)
	fmt.Println("Database initialized with sample data")
	fmt.Println()
	
	// Listen
	err := outstation.Listen(port)
	if err != nil {
		log.Fatalf("Listen failed: %v", err)
	}
	
	// Run event loop
	fmt.Println("Waiting for connections...")
	err = outstation.Run()
	if err != nil {
		log.Fatalf("Run failed: %v", err)
	}
}
