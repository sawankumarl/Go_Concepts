package main

import (
	"fmt"
)

type IDBConnect interface {
	connect()
}

type conDB struct {
	db IDBConnect
}

func (get *conDB) getConnectionMain() {
	get.db.connect()
}

type mysqlConnection struct{}

func (m *mysqlConnection) connect() {
	fmt.Println("mysql connenct")
}

type plsqlConnection struct{}

func (p *plsqlConnection) connect() {
	fmt.Println("plsql connenct")
}

func main() {

	mysql := mysqlConnection{}
	conn1 := conDB{
		db: &mysql,
	}
	conn1.getConnectionMain()

}
