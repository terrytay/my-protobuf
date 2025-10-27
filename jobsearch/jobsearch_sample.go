package jobsearch

import (
	"log"

	"github.com/terrytay/my-protobuf/protogen/job"
	"github.com/terrytay/my-protobuf/protogen/jobsearch"
	"github.com/terrytay/my-protobuf/protogen/software"
	"google.golang.org/protobuf/encoding/protojson"
)

func JobSearchSoftware() {
	js := jobsearch.JobSoftware{
		JobSoftwareId: 777,
		Application: &software.Application{
			Version:   "1.0.0",
			Name:      "The Amazing Proto",
			Platforms: []string{"Mac", "Linux", "Windows"},
		},
	}

	jsonBytes, _ := protojson.Marshal(&js)

	log.Println(string(jsonBytes))
}

func JobSearchCandidate() {
	jc := jobsearch.JobCandidate{
		JobCandidateId: 888,
		Application: &job.Application{
			ApplicationId:     887,
			ApplicantFullName: "Bernard Ong",
			ApplicantEmail:    "bernardong@gmail.com",
			ApplicantPhone:    "88888888",
		},
	}
	jsonBytes, _ := protojson.Marshal(&jc)
	log.Println(string(jsonBytes))
}
