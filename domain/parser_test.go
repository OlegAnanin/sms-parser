package domain
import "testing"
func TestParser(t *testing.T){
    cases:=[]struct{text string; want Result}{
        {"ЗАБЛОКИРУЙТЕ 1234567890123456",Result{"1234567890123456","","block"}},
        {"Разблокируйте +79990000000",Result{"","+79990000000","unblock"}},
        {"карта 1234",Result{"","","unknown"}},
        {"12345678901234567",Result{"","","unknown"}},
        {"заблокировать или разблокировать?",Result{"","","unknown"}},
    }
    for _,c:=range cases{if got:=(Parser{}).Parse(c.text);got!=c.want{t.Errorf("%q: got %+v want %+v",c.text,got,c.want)}}
}
