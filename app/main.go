package main

import (
	"bytes"
	"fmt"
	"net"

	"github.com/codecrafters-io/dns-server-starter-go/dns"
)

func main() {
	// You can use print statements as follows for debugging, they'll be visible when running tests.
	fmt.Println("Logs from your program will appear here!")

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
			answers, err := lookup(query.Questions)
			if err != nil {
				fmt.Println("Error resolving answers:", err)
			}

			response = &dns.Message{
				Header: dns.Header{Id: query.Id,
					Flags: dns.HeaderFlags{
						QueryResponse:    true,
						OperationCode:    query.Flags.OperationCode,
						RecursionDesired: query.Flags.RecursionDesired,
						ResponseCode:     0,
					},
					QuestionCount: query.QuestionCount,
				},
				Questions: query.Questions,
				Answers:   answers,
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

func lookup(questions []dns.Question) (answers []dns.ResourceRecord, err error) {
	for _, q := range questions {
		rr := dns.ResourceRecord{
			Name:       q.Labels,
			Type:       q.Type,
			Class:      q.Class,
			TimeToLive: 3600,
			RData:      []byte{216, 150, 1, 1},
		}

		answers = append(answers, rr)
	}
	return answers, nil
}
