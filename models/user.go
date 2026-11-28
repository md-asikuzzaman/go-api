package models

type User struct {
    ID    int    `json:"id"`
    Name  string `json:"name"`
    Email string `json:"email"`
    Age   int    `json:"age"`
}


var Users = []User{
    {ID: 1, Name: "Asik"},
    {ID: 2, Name: "Rahim"},
}