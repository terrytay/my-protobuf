package basic

import (
	"log"

	"github.com/terrytay/my-protobuf/protogen/basic"

	"google.golang.org/protobuf/encoding/protojson"
)

func UserGroup() {
	terry := basic.User{
		Id:       99,
		Username: "superman",
		IsActive: true,
		Password: []byte("hahahah"),
		Emails:   []string{"superman@gmail.com", "superman@dc.com"},
		Gender:   basic.Gender_GENDER_MALE,
	}

	bernard := basic.User{
		Id:       98,
		Username: "bernard",
		IsActive: true,
		Password: []byte("gay"),
		Emails:   []string{"bernard@gmail.com", "bernard@dc.com"},
		Gender:   basic.Gender_GENDER_FEMALE,
	}

	userGroup := basic.UserGroup{
		GroupId:     100,
		GroupName:   "Commandos",
		Description: "CSLC troops",
		Roles:       []basic.Role{basic.Role_ROLE_USER, basic.Role_ROLE_ADMIN},
		Users:       []*basic.User{&terry, &bernard},
	}

	jsonBytes, _ := protojson.Marshal(&userGroup)

	log.Println(string(jsonBytes))
}
