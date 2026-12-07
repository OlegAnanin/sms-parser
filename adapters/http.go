package adapters
import (
    "encoding/json"
    "errors"
    "io"
    "net/http"
    "sms/application"
)
func Handler(s application.Service) http.HandlerFunc {
    return func(w http.ResponseWriter,r *http.Request) {
        w.Header().Set("Content-Type","application/json")
        fail:=func(code int,msg string){ w.WriteHeader(code); json.NewEncoder(w).Encode(map[string]string{"error":msg}) }
        var req struct { Text string `json:"text"` }
        d:=json.NewDecoder(http.MaxBytesReader(w,r.Body,32768))
        d.DisallowUnknownFields()
        if d.Decode(&req)!=nil || d.Decode(new(any))!=io.EOF { fail(400,"invalid request"); return }
        result,err:=s.Run(req.Text)
        if errors.Is(err,application.ErrInput){fail(400,"invalid request");return}
        if err!=nil {fail(500,"audit unavailable");return}
        json.NewEncoder(w).Encode(result)
    }
}
