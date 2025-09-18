	package main 
	import "fmt"
	func main() { 
		datachan := make(chan string)
		select{
		case data := <- datachan:
			fmt.Println(data)
		default:	
			fmt.Println("Данных нет")
		}
	}