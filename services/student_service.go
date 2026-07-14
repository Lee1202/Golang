package services

import (
	"fmt"

	"student-management-system/database"
	"student-management-system/models"
)

func AddStudent() {

	var s models.Student

	fmt.Print("Enter ID : ")
	fmt.Scan(&s.ID)

	fmt.Print("Enter Name : ")
	fmt.Scan(&s.Name)

	fmt.Print("Enter Age : ")
	fmt.Scan(&s.Age)

	fmt.Print("Enter Department : ")
	fmt.Scan(&s.Department)

	_, err := database.DB.Exec(
		"INSERT INTO student(id,name,age,department) VALUES($1,$2,$3,$4)",
		s.ID,
		s.Name,
		s.Age,
		s.Department,
	)

	if err != nil {
		fmt.Println(err)
		return
	}

	fmt.Println("Student Added Successfully")
}

func UpdateStudent() {

	var id int
	var name string
	var age int
	var dept string

	fmt.Print("Enter Student ID : ")
	fmt.Scan(&id)

	fmt.Print("Enter New Name : ")
	fmt.Scan(&name)

	fmt.Print("Enter New Age : ")
	fmt.Scan(&age)

	fmt.Print("Enter Department : ")
	fmt.Scan(&dept)

	result, err := database.DB.Exec(
		"UPDATE student SET name=$1, age=$2, department=$3 WHERE id=$4",
		name,
		age,
		dept,
		id,
	)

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

func DeleteStudent() {

	var id int

	fmt.Print("Enter Student ID : ")
	fmt.Scan(&id)

	result, err := database.DB.Exec(
		"DELETE FROM student WHERE id=$1",
		id,
	)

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

func SearchStudent() {

	var id int

	fmt.Print("Enter Student ID : ")
	fmt.Scan(&id)

	var s models.Student

	err := database.DB.QueryRow(
		"SELECT id,name,age,department FROM student WHERE id=$1",
		id,
	).Scan(
		&s.ID,
		&s.Name,
		&s.Age,
		&s.Department,
	)

	if err != nil {
		fmt.Println("Student Not Found")
		return
	}

	fmt.Println("ID :", s.ID)
	fmt.Println("Name :", s.Name)
	fmt.Println("Age :", s.Age)
	fmt.Println("Department :", s.Department)
}

func ListStudents() {

	rows, err := database.DB.Query(
		"SELECT id,name,age,department FROM student",
	)

	if err != nil {
		fmt.Println(err)
		return
	}

	defer rows.Close()

	for rows.Next() {

		var s models.Student

		rows.Scan(
			&s.ID,
			&s.Name,
			&s.Age,
			&s.Department,
		)

		fmt.Println("------------------------")
		fmt.Println("ID :", s.ID)
		fmt.Println("Name :", s.Name)
		fmt.Println("Age :", s.Age)
		fmt.Println("Department :", s.Department)
	}
}
