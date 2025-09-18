package main
import ( "fmt"; "time")
func main() {
	done := make(chan bool)
	go func() {
		for {
			select{
			case <- done:
				fmt.Println("Нужно больше золота")
				return	
			default:
		fmt.Println("Нужно построить зиккурат")
		time.Sleep(time.Second)
			}
		}
	}()
	time.Sleep(7*time.Second)
	done <- true
	time.Sleep(100*time.Millisecond)
}