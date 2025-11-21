package main

import "fmt"

const hellomodifier string = "Hello "; 
func Hello(name string) string {
	return hellomodifier+ name;
}

func main(){
	fmt.Println(Hello("jeff"));
}
