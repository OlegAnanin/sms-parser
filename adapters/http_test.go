package adapters
import ("testing";"net/http/httptest";"net/http";"os";"log";"strings";"io";"fmt";"encoding/json";"sms/application";"sms/domain")
func TestHTTP(t *testing.T){
    path:=t.TempDir()+"/audit"
    f,err:=os.Create(path);if err!=nil{t.Fatal(err)}
    defer f.Close()
    m:=new(Metrics)
    h:=httptest.NewServer(Handler(application.Service{Parser:domain.Parser{},Audit:Audit{log.New(f,"",0)},Metrics:m}))
    defer h.Close()
    post:=func(body string,status int) string {
        resp,err:=http.Post(h.URL,"application/json",strings.NewReader(body));if err!=nil{t.Fatal(err)}
        defer resp.Body.Close()
        b,err:=io.ReadAll(resp.Body);if err!=nil || resp.StatusCode!=status || !json.Valid(b){t.Fatalf("%d %s %v",resp.StatusCode,b,err)}
        return string(b)
    }
    for _,bad:=range []string{`{}`,`{"text":" "}`,`{"text":"a"}{}`,`{"text":1}`,fmt.Sprintf(`{"text":"%s"}`,strings.Repeat("я",2049))}{post(bad,400)}
    for i:=0;i<2;i++{var got domain.Result
        err:=json.Unmarshal([]byte(post(`{"text":"Заблокировать 1234567890123456"}`,200)),&got)
        if err!=nil || got!=(domain.Result{Card:"1234567890123456",Type:"block"}){t.Fatal(got,err)}
    }
    b,err:=os.ReadFile(path);if err!=nil || string(b)!="operation=block\noperation=block\n"{t.Fatal(string(b),err)}
    f.Close();post(`{"text":"проверка"}`,500)
    if m.Total.Load()!=2{t.Fatal(m.Total.Load())}
}
