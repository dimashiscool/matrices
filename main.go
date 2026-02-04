package main
import "fmt"

func main() {
  // Task 1
  runExercises := []string{"run", "jog", "run fast", "run faster", "run even faster"}
  walkExercises := []string{"walk", "walk fast", "walk faster", "walk even faster"}
  fmt.Println(len(runExercises))
  fmt.Println(len(walkExercises))
  
  // Task 2
  subjectsList := []string{"Физика", "Химия", "География"}
  fmt.Println(subjectsList[0], subjectsList[len(subjectsList)-1])
  subjectsList[1] = "Биология"
  fmt.Println(subjectsList)
  
  // Task 3
  data := []string{"Tom", "35", "New York"}

  name := data[0]
  age := data[1]
  home := data[2]

  fmt.Println(name, age, home)
  
  // Task 4
  numbersList := []int{1, 2, 3, 4, 5}
  for i := 0; i < len(numbersList); i++ {
      if numbersList[i] == 3 {
          fmt.Println("Число 3 есть в массиве")
          break
      } else if i == (len(numbersList) - 1) {
          fmt.Println("Число 3 отсутствует в массиве")
          break
      }
  
  }
  
  // Task 5
  friendsList := []string{"Harry", "Ron", "Hermione", "Dumbledore", "Rodrick"}
  
  for i := 0; i < len(friendsList); i++ {
      if friendsList[i] == "Bekbolat" {
          fmt.Println("Мне очень повезло")
          break
      } else if i == (len(friendsList) - 1) {
          fmt.Println("Мне не повезло")
          break
      }
  
  }
  
  // Task 6
  firstList := []int{1, 2, 3}
  secondList := []int{1, 2, 4}
  sameCount := 0
  
  if len(firstList) == len(secondList) {
      for i := 0; i < len(firstList); i++ {
          if firstList[i] == secondList[i] {
              sameCount++
          }
      }
      if sameCount == len(firstList) {
          fmt.Println("Массивы равны")
      } else {
          fmt.Println("Массивы не равны")
      }
  } else {
      fmt.Println("Массивы не равны")
  }
  
  // Task 7
  myWishList := []string{"Blue Suede Shoes", "Blue Apples", "iPhone 6"}
  friendsWishList := []string{"Socks", "Samsung tablet", "iPhone 8 Plus", "iPod Nano", "Sony Walkman"}
  registrationList := myWishList
  
  for i := 0; i < len(friendsWishList); i++ {
      registrationList = append(registrationList, friendsWishList[i])
  }
  fmt.Println(registrationList)
  
  // Task 8
  toyList := []string{"Car", "Doll", "Ball"}
  testToyList := [3]string{}
  
  for i := 0; i < len(toyList); i++ {
      testToyList[i] = toyList[i]
  }
  
  testToyList[1] = "Boat"
  fmt.Println(toyList)
  fmt.Println(testToyList)
}
