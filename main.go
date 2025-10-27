package main

import (
	"fmt"
	"log"
	"time"

	"github.com/terrytay/my-protobuf/jobsearch"
)

type logwriter struct{}

func (writer logwriter) Write(bytes []byte) (int, error) {
	// Implement the Write method to write bytes to the log
	return fmt.Print(time.Now().Format("15:04:05") + " " + string(bytes))
}

func main() {
	log.SetFlags(0)
	log.SetOutput(logwriter{})

	// basic.User()
	// basic.UserGroup()
	jobsearch.JobSearchSoftware()
	jobsearch.JobSearchCandidate()
}
