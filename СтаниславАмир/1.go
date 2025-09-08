package main

import (
 "fmt"
 "math/rand"
 "time"
)


 func movieGenre(genre string) string {
 movies := map[string][]string{
  "комедия": {"Элвин и бурундуки", "мылодраммы", "тачки", "монстры на каникулах", "1+1", },
  "драма":   {"Побег из Шоушенка", "Форрест Гамп", "собачья жизнь", "зеленая миля", "ford против ferrari"},
 }
 if list, ok := movies[genre]; ok {
  return list[rand.Intn(len(list))]
 }
 return "Не знаю такого жанра"
}

func movieMood(mood string) string {
 movies := map[string][]string{
  "веселое":   {"Мальчишник в Вегасе", "Одноклассники", "люди в черном "," один дома"," круэлла"},
  "грустное":  {"Хатико", "Зеленая миля", "в погоне за счастьем", "игры разума", "мальчик в полосатой пижаме"},
 }
 if list, ok := movies[mood]; ok {
  return list[rand.Intn(len(list))]
 }
 return "Не знаю такого настроения"
}
func musicGenre(genre string) string {
 music := map[string][]string{
  "поп": {"Amir", "киркоров", "тимати", "крид", "макан"},
  "рок": {"пол макартни", "майк науменко", "джон дикон", "цой", "александр маршал"},
 }
 if list, ok := music[genre]; ok {
  return list[rand.Intn(len(list))]
 }
 return "Не знаю такого жанра"
}

func musicMood(mood string) string {
 music := map[string][]string{
  "веселое": {"один в поле воин - bearwolf", "бобр - slava scripka", "на титанике - insta samka", "на часах ноль ноль - dabro"},
  "грустное": {"цветами радуги - пирокинесис", "вальс - рамиль", " мой кайф - фараон", "роблокс удалила мне мама -Lemaier "},
 }
 if list, ok := music[mood]; ok {
  return list[rand.Intn(len(list))]
 }
 return "Не знаю такого настроения"
}
func joke() string {
 jokes := []string{
  "Штирлиц знал наверняка. Наверняк не знал Штирлица.",
  "Штирлиц склонился над картой мира. Его неудержимо рвало на родину.",
  "Штириц хотел повесить занавеску, но сделать это было сложно. Занавеску визжал и отбивался плоскогубцами.",
   "Штирлиц топил печку. Через час печка утонула.",
    "Штирлиц пришел к выводу. Но Вывода не оказалось дома.",
 }
 return jokes[rand.Intn(len(jokes))]
}
func showMerch() {
    fmt.Println("🛍️  Весь мерч:")
    fmt.Println("1. Футболка с логотипом - 1000")
    fmt.Println("2. Кружка с котиком - 500") 
    fmt.Println("3. Наклейки для ноутбука - 200")
    fmt.Println("4. Толстовка с капюшоном - 1500")
    fmt.Println("5. Блокнот - 200")
}

func buyMerch(id int) string {
 products := map[int]string{
  1: "Футболка",
  2: "Кружка", 
  3: "Наклейка",
 }
 if product, ok := products[id]; ok {
  return product
 }
 return "Товар не найден"
}
func main() {
rand.Seed(time.Now().UnixNano())

fmt.Println("Привет! Я чат-бот. Вот что я умею:")
 fmt.Println("1 - фильм по жанру")
 fmt.Println("2 - фильм по настроению") 
 fmt.Println("3 - музыка по жанру")
 fmt.Println("4 - музыка по настроению")
 fmt.Println("5 - анекдот")
 fmt.Println("6 - мерч")
 fmt.Println("7 - купить")
 fmt.Println("0 - выход")

 for {
  fmt.Print("Выбери команду: ")
  var cmd int
  fmt.Scan(&cmd)

  switch cmd {
  case 1:
   fmt.Print("Введи жанр: ")
   var genre string
   fmt.Scan(&genre)
   fmt.Println("Фильм:", movieGenre(genre))
   
  case 2:
   fmt.Print("Введи настроение: ")
   var mood string
   fmt.Scan(&mood)
   fmt.Println("Фильм:", movieMood(mood))
   
  case 3:
   fmt.Print("Введи жанр: ")
   var genre string
   fmt.Scan(&genre)
   fmt.Println("Трек:", musicGenre(genre))
   
  case 4:
   fmt.Print("Введи настроение: ")
   var mood string
   fmt.Scan(&mood)
   fmt.Println("Трек:", musicMood(mood))
   
  case 5:
   fmt.Println("Анекдот:", joke())
   
  case 6:
   showMerch()
   
  case 7:
   fmt.Print("Введи ID товара: ")
   var id int
   fmt.Scan(&id)
   fmt.Println("Куплено:", buyMerch(id))
   
  case 0:
   fmt.Println("досвидос")
   return
   
  default:
   fmt.Println("Не знаю такую команду")
  }
 }
}
