package application

import (
    "errors"
    "strings"
    "unicode/utf8"
    "sms/domain"
)

type Extractor interface { Parse(string) domain.Result }
type Audit interface { Record(string) error }
type Metrics interface { Count() }
type Service struct {
    Parser Extractor
    Audit Audit
    Metrics Metrics
}
const MaxText = 2048
var ErrInput = errors.New("invalid text")

func (s Service) Run(text string) (domain.Result,error) {
    if strings.TrimSpace(text)=="" || utf8.RuneCountInString(text)>MaxText {
        return domain.Result{}, ErrInput
    }
    result := s.Parser.Parse(text)
    if err:=s.Audit.Record(result.Type); err!=nil { return domain.Result{},err }
    s.Metrics.Count()
    return result,nil
}
