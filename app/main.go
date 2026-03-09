package main

import (
	"bytes"
	"flag"
	"fmt"
	"net"

	"github.com/codecrafters-io/dns-server-starter-go/dns"
)

var resolver = flag.String("resolver", "127.0.0.1:53", "DNS resolver address")

func main() {
	flag.Parse()
	fmt.Printf("Resolver provided as %s\n", *resolver)

	udpAddr, err := net.ResolveUDPAddr("udp", "127.0.0.1:2053")
	if err != nil {
		fmt.Println("Failed to resolve UDP address:", err)
		return
	}

	udpConn, err := net.ListenUDP("udp", udpAddr)
	if err != nil {
		fmt.Println("Failed to bind to address:", err)
		return
	}
	defer func(udpConn *net.UDPConn) {
		_ = udpConn.Close()
	}(udpConn)

	buf := make([]byte, 512)

	for {
		size, source, err := udpConn.ReadFromUDP(buf)
		if err != nil {
			fmt.Println("Error receiving data:", err)
			break
		}

		var query *dns.Message
		query, err = dns.ReadMessage(bytes.NewReader(buf[:size]))
		if err != nil {
			fmt.Println("Error decoding message:", err)
			break
		}
		fmt.Printf("Received: %s\n", query)

		// Respond to message
		var response *dns.Message
		if query.Flags.OperationCode == 0 {
			response, err = resolve(query)
			if err != nil {
				fmt.Println("Error resolving response:", err)
				break
			}
			fmt.Printf("Sending: %s\n", response)
		} else {
			response = &dns.Message{
				Header: dns.Header{Id: query.Id,
					Flags: dns.HeaderFlags{
						QueryResponse:    true,
						OperationCode:    query.Flags.OperationCode,
						RecursionDesired: query.Flags.RecursionDesired,
						ResponseCode:     4,
					},
					QuestionCount: query.QuestionCount,
				},
				Questions: query.Questions,
			}
			fmt.Printf("Not implemented: %s\n", response)
		}

		resBytes, err := response.Encode()

		_, err = udpConn.WriteToUDP(resBytes, source)
		if err != nil {
			fmt.Println("Failed to send response:", err)
		}
	}
}

func resolve(query *dns.Message) (response *dns.Message, err error) {
	serverAddr, err := net.ResolveUDPAddr("udp", *resolver)
	if err != nil {
		return nil, err
	}

	conn, err := net.DialUDP("udp", nil, serverAddr)
	if err != nil {
		return nil, err
	}
	defer func(conn *net.UDPConn) {
		_ = conn.Close()
	}(conn)

	rrs := make([]dns.ResourceRecord, 0)
	for _, q := range query.Questions {
		m := &dns.Message{
			Header: dns.Header{
				Id: query.Id,
				Flags: dns.HeaderFlags{
					QueryResponse:    false,
					OperationCode:    query.Flags.OperationCode,
					RecursionDesired: query.Flags.RecursionDesired,
				},
				QuestionCount: 1,
			},
			Questions: []dns.Question{q},
		}

		b, err := m.Encode()
		if err != nil {
			return nil, err
		}

		_, err = conn.WriteToUDP(b, serverAddr)
		if err != nil {
			return nil, err
		}

		b = make([]byte, 1024)
		size, _, err := conn.ReadFromUDP(b)
		if err != nil {
			return nil, err
		}

		r, err := dns.ReadMessage(bytes.NewReader(b[:size]))
		if err != nil {
			return nil, err
		}

		rrs = append(rrs, r.Answers...)
	}

	return &dns.Message{
		Header: dns.Header{
			Id: query.Id,
			Flags: dns.HeaderFlags{
				QueryResponse:    true,
				RecursionDesired: query.Flags.RecursionDesired,
				ResponseCode:     0,
			},
		},
		Questions: query.Questions,
		Answers:   rrs,
	}, nil
}
