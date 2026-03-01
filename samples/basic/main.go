package main

import (
	"fmt"

	"github.com/struckchure/guardian"
)

func main() {
	gs := guardian.NewGuardian[User](guardianConfig)

	// tokens, err := gs.LoginWithPassword(guardian.LoginWithPasswordPayload{
	// 	Email:    "user1@example.com",
	// 	Password: "password1",
	// })
	// if err != nil {
	// 	fmt.Println("err: ", err)
	// }
	// fmt.Printf("%#v\n", tokens)

	// tokens, err = gs.RegisterWithPassword(User{
	// 	Email:    "user1@example.com",
	// 	Password: "password1",
	// })
	// if err != nil {
	// 	fmt.Println("err: ", err)
	// }
	// fmt.Printf("%#v\n", tokens)

	tokens, err := gs.RegisterWithPassword(User{
		Email:    "user2@example.com",
		Password: "password2",
	})
	if err != nil {
		fmt.Println("err: ", err)
	}
	fmt.Printf("%#v\n", tokens)

	tokens, err = gs.LoginWithPassword(guardian.LoginWithPasswordPayload{
		Email:    "user2@example.com",
		Password: "password2",
	})
	if err != nil {
		fmt.Println("err: ", err)
	}
	fmt.Printf("%#v\n", tokens)
}
