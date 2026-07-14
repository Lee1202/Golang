package main

import (
	"fmt"

	"student-management-system/database"
	"student-management-system/services"
)

func main() {

	database.Connect()

	for {

		var choice int

		fmt.Println("\nSTUDENT MANAGEMENT SYSTEM")
		fmt.Println("1.Add Student")
		fmt.Println("2.Update Student")
		fmt.Println("3.Delete Student")
		fmt.Println("4.Search Student")
		fmt.Println("5.List Students")
		fmt.Println("6.Exit")

		fmt.Print("Enter Choice : ")
		fmt.Scan(&choice)

		switch choice {

		case 1:
			services.AddStudent()

		case 2:
			services.UpdateStudent()

		case 3:
			services.DeleteStudent()

		case 4:
			services.SearchStudent()

		case 5:
			services.ListStudents()

		case 6:
			fmt.Println("Thank You")
			return

		default:
			fmt.Println("Invalid Choice")
		}
	}
}
