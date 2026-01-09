package main

import (
	"fmt"
)

type PepeSchnele struct {
	Speed    int
	Charisma int
	Wisdom   int
}

func NewPepeSchnele(speed, charisma, wisdom int) *PepeSchnele {
	return &PepeSchnele{
		Speed:    speed,
		Charisma: charisma,
		Wisdom:   wisdom,
	}
}

func (p *PepeSchnele) GetRating() int {
	return (p.Speed * 2) + (p.Charisma * 3) + p.Wisdom
}

func main() {
	pepe1 := NewPepeSchnele(10, 8, 6)
	pepe2 := NewPepeSchnele(7, 9, 10)

	fmt.Printf(
		"Пепе Шнеле [Скорость: %d, Харизма: %d, Мудрость: %d] | Рейтинг: %d\n",
		pepe1.Speed, pepe1.Charisma, pepe1.Wisdom, pepe1.GetRating(),
	)

	fmt.Printf(
		"Пепе Шнеле [Скорость: %d, Харизма: %d, Мудрость: %d] | Рейтинг: %d\n",
		pepe2.Speed, pepe2.Charisma, pepe2.Wisdom, pepe2.GetRating(),
	)

	if pepe1.GetRating() > pepe2.GetRating() {
		fmt.Println("Первый Пепе Шнеле обладает более высоким рейтингом.")
	} else if pepe1.GetRating() < pepe2.GetRating() {
		fmt.Println("Второй Пепе Шнеле обладает более высоким рейтингом.")
	} else {
		fmt.Println("Рейтинги Пепе Шнеле равны.")
	}
}
