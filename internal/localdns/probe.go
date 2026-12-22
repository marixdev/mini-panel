package localdns

import (
	"context"
	"crypto/rand"
	"encoding/binary"
	"fmt"
	"net"
	"time"

	"golang.org/x/net/dns/dnsmessage"
)

// SecondarySerial queries an authoritative server directly, without recursion.
func SecondarySerial(ctx context.Context, address, zone string) (uint32, error) {
	if !validAddress(address) || !ValidZoneName(zone) {
		return 0, fmt.Errorf("invalid DNS server or zone")
	}
	name, err := dnsmessage.NewName(zone + ".")
	if err != nil {
		return 0, err
	}
	var id [2]byte
	if _, err := rand.Read(id[:]); err != nil {
		return 0, err
	}
	q := dnsmessage.Message{
		Header:    dnsmessage.Header{ID: binary.BigEndian.Uint16(id[:])},
		Questions: []dnsmessage.Question{{Name: name, Type: dnsmessage.TypeSOA, Class: dnsmessage.ClassINET}},
	}
	packet, err := q.Pack()
	if err != nil {
		return 0, err
	}
	ctx, cancel := context.WithTimeout(ctx, 3*time.Second)
	defer cancel()
	c, err := (&net.Dialer{}).DialContext(ctx, "udp", net.JoinHostPort(address, "53"))
	if err != nil {
		return 0, err
	}
	defer c.Close()
	deadline, _ := ctx.Deadline()
	if err := c.SetDeadline(deadline); err != nil {
		return 0, err
	}
	if _, err := c.Write(packet); err != nil {
		return 0, err
	}
	buf := make([]byte, 4096)
	n, err := c.Read(buf)
	if err != nil {
		return 0, err
	}
	var answer dnsmessage.Message
	if err := answer.Unpack(buf[:n]); err != nil {
		return 0, err
	}
	if answer.ID == q.ID && answer.Response && answer.Authoritative && answer.RCode == dnsmessage.RCodeSuccess {
		for _, rr := range answer.Answers {
			if soa, ok := rr.Body.(*dnsmessage.SOAResource); ok && rr.Header.Name == name && rr.Header.Class == dnsmessage.ClassINET {
				return soa.Serial, nil
			}
		}
	}
	return 0, fmt.Errorf("no authoritative SOA for %s", zone)
}
