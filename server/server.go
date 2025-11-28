package main

import (
	"fmt"
	"io"
	"strings"

	// "io/ioutil"

	"net/http"
)

func handler(w http.ResponseWriter, r *http.Request) {
	fmt.Fprintf(w, "Server set up easily")
}

func main() {
	// http.HandleFunc("/", handler)
	// we set up a server let's make a GET request
	// response, err := http.Get("https://jsonplaceholder.typicode.com/posts")
	// if err != nil {
	// 	panic("Something went wrong")
	// }
	// fmt.Println("we got: ", response.StatusCode)
	// content, _ := io.ReadAll(response.Body)
	// fmt.Printf(string(content))
	// log.Fatal(http.ListenAndServe(":8080", nil))
	PostRequestMaker()
}
func PostRequestMaker() {
	url := "https://postman-echo.com/post"
	bodyPost := `
	{
	"name":"Arun Panwar"
	}`
	payload := strings.NewReader(bodyPost)
	res, err := http.Post(url, "application/json", payload)
	if err != nil {
		panic("Failed to make the request")
	}
	defer res.Body.Close()
	content, _ := io.ReadAll(res.Body)
	getit := string(content)
	fmt.Println(getit)

}
