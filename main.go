package main

import "fmt"

func calculate(a, b int, op string){
	fmt.Printf("Result: ")
	if(op == "+"){
		fmt.Printf("%d\n", (a+b))
	}else if(op == "-"){
		fmt.Printf("%d\n", (a-b))
	}else if(op == "*"){
		fmt.Printf("%d\n", (a*b))
	}else if(op == "/"){
		fmt.Printf("%d\n", (a/b))
	}else{
		fmt.Printf("Invalid operator is entered\n")
	}
}

func main(){
	var a int
	var b int
	var op string
	fmt.Println("Enter two numbers & also the operator: ")
	fmt.Scan(&a, &b, &op)
	calculate(a, b, op)
}
