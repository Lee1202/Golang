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

func main() {

	connectDB()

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

	_, err := db.Exec("INSERT INTO student (id, name, age, department) VALUES ($1, $2, $3, $4)", s.id, s.name, s.age, s.department)

	if err != nil {
		fmt.Println("Error inserting student into database:", err)
		return
	}

	fmt.Println("Student Added Successfully")

}

func updatestudent() {

	var id int
	var name string
	var age int
	var department string

	fmt.Println("Enter student id :")
	fmt.Scan(&id)

	fmt.Println("Enter New Name :")
	fmt.Scan(&name)

	fmt.Println("Enter New Age :")
	fmt.Scan(&age)

	fmt.Println("Enter New Department:")
	fmt.Scan(&department)

	result, err := db.Exec("UPDATE student SET name=$1, age=$2, department=$3 WHERE id=$4", name, age, department, id)

	if err != nil {
		fmt.Println(err)
		return
	}

	rows, _ := result.RowsAffected()
	if rows == 0 {
		fmt.Println("Student Not Found")
		return
	}

	fmt.Println("Student Updated Successfully")
}

func deletestudent() {

	var id int

	fmt.Println("Enter Student ID To Delete :")
	fmt.Scan(&id)

	result, err := db.Exec("DELETE FROM student WHERE id=$1", id)

	if err != nil {
		fmt.Println(err)
		return
	}

	rows, _ := result.RowsAffected()
	if rows == 0 {
		fmt.Println("Student Not Found")
		return
	}

	fmt.Println("Student Deleted Successfully")
}

func searchstudent() {

	var id int

	fmt.Println("Enter Student ID :")
	fmt.Scan(&id)

	var s student

	err := db.QueryRow("SELECT id, name, age, department FROM student WHERE id=$1", id).Scan(&s.id, &s.name, &s.age, &s.department)

	if err != nil {
		fmt.Println("Student Not Found")
		return
	}

	fmt.Println("Student Found")
	fmt.Println("ID :", s.id)
	fmt.Println("Name :", s.name)
	fmt.Println("Age :", s.age)
	fmt.Println("Department :", s.department)

}

func liststudent() {

	rows, err := db.Query("SELECT id, name, age, department FROM student")

	if err != nil {
		fmt.Println("Error retrieving students from database:", err)
		return
	}

	defer rows.Close()

	fmt.Println("Student List")

	for rows.Next() {
		var s student
		err := rows.Scan(&s.id, &s.name, &s.age, &s.department)
		if err != nil {
			fmt.Println("Error scanning student from database:", err)
			return
		}
		fmt.Println("ID :", s.id)

		fmt.Println("Name :", s.name)

		fmt.Println("Age :", s.age)

		fmt.Println("Department :", s.department)

	}

}
