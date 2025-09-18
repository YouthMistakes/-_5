package main 
import ( "fmt"; "time")
func main() {
	stop := make(chan bool)
	working := 3 // горутины
	for i := 1; i<=3; i++ {
		go func(id int) {
			for{
				select{
				case <- stop:
					fmt.Printf("Зиккурат %d остановился\n", id)
					working--
					return
				default:
					fmt.Printf("Зиккурат %d работает\n", id)
					time.Sleep(time.Second)
				}
			}
		}(i)
	}
	time.Sleep(2* time.Second)
	close(stop)
	for working > 0 {
		time.Sleep(100 * time.Millisecond)
	}
	fmt.Println("Полная остановка")
}