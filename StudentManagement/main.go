package main

import (
	"fmt"
)

type student struct {
	id         int
	name       string
	age        int
	department string
}

var students []student

func main() {

	var choice int

	for {

		fmt.Println("STUDENT MANAGEMENT SYSTEM")
		fmt.Println("1. Add Student")
		fmt.Println("2. Update Student")
		fmt.Println("3. Delete Student")
		fmt.Println("4. Search Student")
		fmt.Println("5. List Student")
		fmt.Println("6. Exit")

		fmt.Println("ENTER YOUR CHOICE :")
		fmt.Scan(&choice)

		switch choice {

		case 1:
			addstudent()

		case 2:
			updatestudent()

		case 3:
			deletestudent()

		case 4:
			searchstudent()

		case 5:
			fmt.Println("List Selected Student")
			liststudent()

		case 6:
			fmt.Println("Thank You")
			return

		default:
			fmt.Println("INVALID CHOICE")

		}
	}
}

func addstudent() {

	var s student

	fmt.Println("Enter Student ID :")
	fmt.Scan(&s.id)

	fmt.Println("Enter Student Name :")
	fmt.Scan(&s.name)

	fmt.Println("Enter Student  Age:")
	fmt.Scan(&s.age)

	fmt.Println("Enter Student  Department:")
	fmt.Scan(&s.department)

	students = append(students, s)

	fmt.Println("Student Add Sucessfully")

}

func updatestudent() {

	var id int

	fmt.Println("Enter Student ID To Update :")
	fmt.Scan(&id)

	for i := 0; i < len(students); i++ {

		if students[i].id == id {

			fmt.Println("Enter New Name :")
			fmt.Scan(&students[i].name)

			fmt.Println("Enter New Age :")
			fmt.Scan(&students[i].age)

			fmt.Println("Enter New Department:")
			fmt.Scan(&students[i].department)

		}
	}

	fmt.Println("Student Not Found")

}

func deletestudent() {

	var id int

	fmt.Println("Enter Student ID To Update :")
	fmt.Scan(&id)

	for i := 0; i < len(students); i++ {

		if students[i].id == id {

			students = append(students[:i], students[i+1:]...)

			fmt.Println("Student Deteted Successfully")

		}
	}

	fmt.Println("Student Not Found")
}

func searchstudent() {

	var id int

	fmt.Println("Enter Student ID :")
	fmt.Scan(&id)

	for i := 0; i < len(students); i++ {

		if students[i].id == id {

			fmt.Println("Studenet Found ")

			fmt.Println("ID :", students[i].id)

			fmt.Println("Name :", students[i].name)

			fmt.Println("Age :", students[i].age)

			fmt.Println("Department :", students[i].department)
			return
		}

	}

	fmt.Println("Student Not Found")

}

func liststudent() {

	if len(students) == 0 {

		fmt.Println("Student Not Found")
		return
	}

	fmt.Println("Student List")

	for i := 0; i < len(students); i++ {

		fmt.Println("ID :", students[i].id)

		fmt.Println("Name :", students[i].name)

		fmt.Println("Age :", students[i].age)

		fmt.Println("Department :", students[i].department)

	}

}
