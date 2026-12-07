package main

import (
	"fmt"
	"net/http"
)

var shortGolang = "Watch GO crash course"
var fullGolang = "Watch Full Go course"
var rewardDessert = "Reward myself"
var taskItems = []string{shortGolang, fullGolang, rewardDessert}

func main() {

	http.HandleFunc("/", helloUser)
	http.HandleFunc("/show-tasks", showTasks)

	http.ListenAndServe(":8080", nil)
}

func helloUser(writer http.ResponseWriter, request *http.Request){
	var greeeting = "Hello user. Welcome to our Todolist App"
	fmt.Fprintln(writer, greeeting)
}

func showTasks(writer http.ResponseWriter, request *http.Request){
	for _, task:= range taskItems{
		fmt.Fprintln(writer, task)
	}
}
