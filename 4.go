package main 
import ( "fmt"; "time")
func main()  {
	hp := make(chan string)
	lp := make(chan string)
	go func() {
		for task := range hp {
			fmt.Println("Срочные:", task)
			time.Sleep(500 * time.Millisecond)
		}
	}()
	go func() {
		for task := range lp {
			fmt.Println("Обычные:", task)
			time.Sleep(2 * time.Second)
		}
	}()
	hp <- "Построить дерево"
	hp <- "Посадить сына"
	lp <- "вырастить дом"
	lp <- "Найти работу(не закладки)"
	time.Sleep(5 * time.Second)
	close(hp)
	close(lp)
	fmt.Println("Все приоритеты расставлены")
}
