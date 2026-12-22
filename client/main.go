package main

import (
	"bytes"
	u "client/pb"
	"encoding/json"
	"fmt"
	"io"
	"log"
	"net/http"
	"time"

	"google.golang.org/protobuf/proto"
)

type UserJSON struct {
	Id       int32   `json:"id"`
	Name     string  `json:"name"`
	Email    string  `json:"email"`
	IsActive bool    `json:"isActive"`
	Score    float32 `json:"score"`
}

var client = &http.Client{Timeout: 10 * time.Second}

func roundTrip(url, contentType string, data []byte) (time.Duration, error) {
	start := time.Now()
	resp, err := client.Post(url, contentType, bytes.NewReader(data))
	if err != nil {
		return 0, err
	}
	defer resp.Body.Close()
	if _, err = io.Copy(io.Discard, resp.Body); err != nil {
		return 0, err
	}
	if resp.StatusCode != http.StatusOK {
		return 0, fmt.Errorf("%s: %s", url, resp.Status)
	}
	return time.Since(start), nil
}

func average(durations []time.Duration) time.Duration {
	var total time.Duration
	for _, d := range durations {
		total += d
	}
	return total / time.Duration(len(durations))
}

func main() {
	userProto := u.User{
		Id:       1,
		Name:     "John Doe",
		Email:    "john@doe.com",
		IsActive: true,
		Score:    100.0,
	}
	userJson := UserJSON{
		Id:       1,
		Name:     "John Doe",
		Email:    "john@doe.com",
		IsActive: true,
		Score:    100.0,
	}

	jsonData, err := json.Marshal(userJson)
	if err != nil {
		log.Fatal(err)
	}
	protoData, err := proto.Marshal(&userProto)
	if err != nil {
		log.Fatal(err)
	}
	var jsonTimes []time.Duration
	var protoTimes []time.Duration

	// Run 3 benchmarks each
	for i := 0; i < 3; i++ {
		jt, err := roundTrip("http://localhost:8080/json", "application/json", jsonData)
		if err != nil {
			log.Fatal(err)
		}
		pt, err := roundTrip("http://localhost:8080/proto", "application/octet-stream", protoData)
		if err != nil {
			log.Fatal(err)
		}
		jsonTimes = append(jsonTimes, jt)
		protoTimes = append(protoTimes, pt)
	}

	// Print result in table
	fmt.Println("\n📊 Benchmark Comparison")
	fmt.Println("-------------------------------------------")
	fmt.Printf("| %-10s | %-15s | %-15s |\n", "Round", "JSON", "PROTOBUF")
	fmt.Println("-------------------------------------------")
	for i := 0; i < 3; i++ {
		fmt.Printf("| %-10d | %-15s | %-15s |\n", i+1, jsonTimes[i], protoTimes[i])
	}
	fmt.Println("-------------------------------------------")
	fmt.Printf("| %-10s | %-15s | %-15s |\n", "Average", average(jsonTimes), average(protoTimes))
	fmt.Println("-------------------------------------------")
}
