package Service

 import (
     "bytes"
     "encoding/json"
     "fmt"
     "io/ioutil"
     "log"
     "net/http"
     "os"
     "github.com/joho/godotenv"
 )
type Token struct {
    Message    string
    Token      string
    Token_type string
}
 type User struct {
     Username string `json:"email"`
     Password string `json:"password"`
 }
func init() {
    // loads values from .env into the system
    if err := godotenv.Load(); err != nil {
        log.Print("No .env file found")
    }
}
 func Login() string  {
     url, exists := os.LookupEnv("URL")
     login, exists := os.LookupEnv("LOGIN")
     password, exists := os.LookupEnv("PASSWORD")

     if !exists {
                 // Print the value of the environment variable
             	fmt.Print(url)
             	return "error"
          }
     user := &User{
         Username: login,
         Password: password,
     }


     // Кодируем структуру User в JSON
     data, err := json.Marshal(user)
     if err != nil {
         fmt.Println(err)
         return "error"
     }

     // Создаем новый запрос
     req, err := http.NewRequest("POST", url + "login", bytes.NewBuffer(data))
     if err != nil {
         fmt.Println(err)
         return "error"
     }

     // Устанавливаем заголовок с типом данных в теле запроса
     req.Header.Set("Content-Type", "application/json")

     // Выполняем запрос
     client := &http.Client{}
     resp, err := client.Do(req)
     if err != nil {
         fmt.Println(err)
         return "error"
     }
     defer resp.Body.Close()
     var tokenResponse Token
     bodyBytes, err := ioutil.ReadAll(resp.Body)
         if err != nil {
             log.Fatal(err)
         }
         bodyString := string(bodyBytes)
          //fmt.Println(bodyString)

      dataToken := []byte(bodyString)
      errToken := json.Unmarshal(dataToken, &tokenResponse)
       if errToken != nil {
              log.Fatal(err)
          }
        return tokenResponse.Token
 }
