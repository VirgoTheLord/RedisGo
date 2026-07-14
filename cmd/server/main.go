package main 

import(
	"fmt"
	"redis/internal/server"
)

func main(){
	srv := server.NewServer(":6379")

	if err := srv.Start(); err != nil {
		fmt.Println(err)
	}
	

}