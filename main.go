package main

import (
	"errors"
	"fmt"
)

func enroll(seats, request int) (int, error) {
	if request <= 0 {
		return 0, errors.New("request must be positive")
	}
	if request > seats {
		return 0, errors.New("not enough seats")
	}
	return seats - request, nil
}

func remainingSeats(capacity, enrolled int) (left int, err error) {
	if enrolled > capacity {
		err = errors.New("enrolled exceeds capacity")
		return // trả left=0, err đã gán
	}
	left = capacity - enrolled
	return
}

func main() {
	// left, err := enroll(11, -12)
	// if err != nil {
	// 	fmt.Println("enroll failed:", err)
	// 	return
	// }
	// fmt.Println("seats left:", left)

	// left, err := enroll(11, 12)
	// if err != nil {
	// 	fmt.Println("enroll failed:", err)
	// 	return
	// }
	// fmt.Println("seats left:", left)

	left, err := enroll(11, 5)
	if err != nil {
		fmt.Println("enroll failed:", err)
		return
	}
	fmt.Println("seats left:", left)

	left, err = remainingSeats(10, 12)
	if err != nil {
		fmt.Println("remainingSeats failed:", err)
		return
	}
	fmt.Println("remaining seats:", left)
}
