package client

import (
	"net"
	"os"
	"testing"
)

func TestBasicCall(t *testing.T) {
	if v := os.Getenv("IN_TRAVIS_CI"); v == "yes" {
		return
	}

	// the test requires a running API server on localhost:8080
	if conn, err := net.Dial("tcp", "localhost:8080"); err != nil {
		t.Skipf("API server is not running on localhost:8080: %v", err)
	} else {
		conn.Close()
	}

	response := map[string]interface{}{}
	if err := NewClient(&Options{
		Token: os.Getenv("TOKEN"),
	}).Call("groups", "list", map[string]interface{}{
		"memberId": "random",
	}, &response); err != nil {
		t.Fatal(err)
	}
	if len(response) > 0 {
		t.Fatal(len(response))
	}
}
