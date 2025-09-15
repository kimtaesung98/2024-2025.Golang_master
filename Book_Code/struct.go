package main

type Type_name struct {
	No    int
	Name  string
	Class int
	Score float64
}

type User struct {
	Name string
	Age  int
}

type VIPUser struct {
	UserInfo User
	Grade    string
	Price    int
}

func main() {
	/*
		var a Type_name
		/*a.No = 1
		a.Name = "Hong"
		a.Class = 2
		a.Score = 95.5

		//fmt.Scanln(&a.No, &a.Name, &a.Class, &a.Score)

		fmt.Println(a.No)
		fmt.Println(a.Name)
		fmt.Println(a.Class)
		fmt.Println(a.Score)

		var b Type_name = Type_name{2, "Hwang", 1, 88.8}
		fmt.Println(b.No)
		fmt.Println(b.Name)
		fmt.Println(b.Class)
		fmt.Println(b.Score)

		var c Type_name = Type_name{
			3,
			"Park",
			3,
			77.7,

		}

		fmt.Println(c.No)
		fmt.Println(c.Name)
		fmt.Println(c.Class)
		fmt.Println(c.Score)

		var d Type_name = Type_name{Name: "Lee", Score: 66.6}
		fmt.Println(d.No)
		fmt.Println(d.Name)
		fmt.Println(d.Class)
		fmt.Println(d.Score)

		var e *Type_name = &Type_name{
			No : 5,
			Name : "Choi",
			Class : 4,
		}
		fmt.Println(e.No)
		fmt.Println(e.Name)
		fmt.Println(e.Class)
		fmt.Println(e.Score)

		user := User{
			Name: "Kim",
			Age: 20,
		}
		vip := VIPUser{
			UserInfo : User{Name:"Lee", Age:30},
			Grade : "Gold",
			Price : 10000,
		}
		fmt.Println(vip.UserInfo.Name)
		fmt.Println(vip.UserInfo.Age)
		fmt.Println(vip.Grade)
		fmt.Println(vip.Price)
		fmt.Println(user.Name)
		fmt.Println(user.Age)
	*/

}
