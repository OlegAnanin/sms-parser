package main
import (
    "fmt"
    "log"
    "os"
    "net/http"
    "time"
    "sms/domain"
    "sms/application"
    "sms/adapters"
)
func run() error {
    path,addr:=os.Getenv("SMS_AUDIT"),os.Getenv("SMS_ADDR")
    if path=="" || addr=="" {return fmt.Errorf("set SMS_AUDIT and SMS_ADDR")}
    f,err:=os.OpenFile(path,os.O_CREATE|os.O_APPEND|os.O_WRONLY,0600)
    if err!=nil{return err}
    defer f.Close()
    metrics:=new(adapters.Metrics)
    service:=application.Service{Parser:domain.Parser{},Audit:adapters.Audit{Logger:log.New(f,"",log.LstdFlags|log.LUTC)},Metrics:metrics}
    mux:=http.NewServeMux()
    mux.HandleFunc("POST /parse",adapters.Handler(service))
    mux.HandleFunc("GET /metrics",func(w http.ResponseWriter,r *http.Request){fmt.Fprintf(w,"sms_processed_total %d\n",metrics.Total.Load())})
    server:=http.Server{Addr:addr,Handler:mux,ReadHeaderTimeout:5*time.Second}
    return server.ListenAndServe()
}
func main(){if err:=run();err!=nil{log.Fatal(err)}}
