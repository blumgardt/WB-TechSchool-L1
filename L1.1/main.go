package main

import "fmt"

type Human struct {
    Name string
    Age  int
}

func (h Human) SayHello() {
    fmt.Printf("Привет, меня зовут %s, мне %d лет\n", h.Name, h.Age)
}

type Action struct {
    Human
    Type  string
}

func main() {
   
    a := Action{
        Human: Human{Name: "Дмитрий", Age: 19},
        Type:  "Программист",
    }

    a.SayHello()

    fmt.Println("Тип действия:", a.Type)
    fmt.Println("Имя из Human:", a.Name)
}