package basic

import (
	"log"

	"github.com/terrytay/my-protobuf/protogen/basic"
)

func User() {
	u := basic.User{
		Id:       99,
		Username: "superman",
		IsActive: true,
		Password: []byte("hahahah"),
		Emails:   []string{"superman@gmail.com", "superman@dc.com"},
		Gender:   basic.Gender_GENDER_MALE,
	}
	log.Println(&u)
}
