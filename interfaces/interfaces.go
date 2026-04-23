package main

import (
	"fmt"
)

func main() {
	fmt.Println("Welcome in the interfaces chapter!")

	c := contractor{
		name:         "Maxence",
		hourlyPay:    2,
		hoursPerYear: 1000,
	}

	ft := fullTime{
		name:   "Alex",
		salary: 3500,
	}

	printEmployeeInfo(c)
	printEmployeeInfo(ft)

	email := email{
		isSubscribed: true,
		body:         "Hey Mel how are you doing?",
		toAddress:    "Meline DANG",
	}

	sms := sms{
		isSubscribed:  true,
		body:          "Hey Dylan how are you doing?",
		toPhoneNumber: "0665203305",
	}

	emailReport, cost := getExpenseReport(email)
	fmt.Printf("Report: %v - Cost: %v\n", emailReport, cost)

	smsReport, cost := getExpenseReport(sms)
	fmt.Printf("Report: %v - Cost: %v\n", smsReport, cost)
}

func printEmployeeInfo(e employee) {
	name := e.getName()
	salary := e.getSalary()

	fmt.Printf("%v earns %v\n", name, salary)
}

type employee interface {
	getName() string
	getSalary() int
}

type contractor struct {
	name         string
	hourlyPay    int
	hoursPerYear int
}

type fullTime struct {
	name   string
	salary int
}

func (c contractor) getName() string {
	return c.name
}

func (c contractor) getSalary() int {
	return c.hoursPerYear * c.hourlyPay
}

func (ft fullTime) getName() string {
	return ft.name
}

func (ft fullTime) getSalary() int {
	return ft.salary
}

func getExpenseReport(e expense) (string, float64) {
	switch smth := e.(type) {
	case email:
		return smth.toAddress, smth.cost()
	case sms:
		return smth.toPhoneNumber, smth.cost()
	default:
		return "", 0.0
	}
}

type expense interface {
	cost() float64
}

type email struct {
	isSubscribed bool
	body         string
	toAddress    string
}

type sms struct {
	isSubscribed  bool
	body          string
	toPhoneNumber string
}

type invalid struct{}

func (e email) cost() float64 {
	if !e.isSubscribed {
		return float64(len(e.body)) * .05
	}
	return float64(len(e.body)) * .01
}

func (s sms) cost() float64 {
	if !s.isSubscribed {
		return float64(len(s.body)) * .1
	}
	return float64(len(s.body)) * .03
}

func (i invalid) cost() float64 {
	return 0.0
}

type formatter interface {
	format() string
}

type plainText struct {
	message string
}

type bold struct {
	message string
}

type code struct {
	message string
}

func sendMessage(format formatter) string {
	return format.format() // Adjusted to call Format without an argument
}
