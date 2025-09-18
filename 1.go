package main
import ( "fmt";"time")
func main() {
	reschan := make(chan string)
	go func() {
		time.Sleep(2*time.Second)
		reschan <- "б"
		close(reschan) 
	}()
	select {
	case result := <- reschan: 
	fmt.Println("9",result)
	case <- time.After(5*time.Second):
	fmt.Println("Таймаут")
	}
	fmt.Println("Завершено")
}
