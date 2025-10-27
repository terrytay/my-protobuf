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
		Address: &basic.Address{
			Street:  "477A Yishun Street 44",
			City:    "Singapore",
			Country: "Singapore",
			Coordinate: &basic.Address_Coordinate{
				Latitude:  18.09,
				Longitude: 29.03,
			},
		},
	}
	log.Println(&u)
}
