package main

import (
	"io"
	"log"
	"github.com/blackcat42/rtranslate-DLX/cli_service"
)

func main() {
	// file, err := os.OpenFile("dlx.log", os.O_CREATE|os.O_WRONLY|os.O_APPEND, 0666)
	// if err != nil {
	//     log.Fatal(err)
	// }
	// defer file.Close()
	// log.SetOutput(file)

	log.SetOutput(io.Discard)
	cli_service.Run()
}
