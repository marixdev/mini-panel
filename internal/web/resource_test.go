package web
import (
    "testing"
    "net/http"
    "net/http/httptest"
    "mpn/internal/resourceprofile"
)
func TestResourceRoutes(t *testing.T) {
    for _,p:=range []string{"/email","/notify","/security/scan/run","/dns/local","/services/mysql/install","/sites/demo/databases","/sites/demo/background","/sites/demo/app/install","/pagespeed"} {
        for _,m:=range []resourceprofile.Mode{resourceprofile.Tiny,resourceprofile.Compact} {
            if resourcePath(m,p) {t.Errorf("%s not blocked in %v",p,m)}
            s:=Server{Resource:m}
            r:=httptest.NewRequest(http.MethodGet,"http://localhost"+p,nil)
            w:=httptest.NewRecorder()
            s.Handler().ServeHTTP(w,r)
            if w.Code!=404 {t.Errorf("%s: %d",p,w.Code)}
        }
        if !resourcePath(resourceprofile.Full,p) {t.Errorf("%s blocked on full",p)}
    }
    if resourcePath(resourceprofile.Tiny,"/services/php-8.4/install") || !resourcePath(resourceprofile.Compact,"/services/php-8.4/install") || !resourcePath(resourceprofile.Tiny,"/sites/demo/files") {t.Fatal("bad service/site policy")}
}
