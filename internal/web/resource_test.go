package web
import (
    "testing"
    "strings"
    "mpn/internal/ctl"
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

func TestResourceServicesUI(t *testing.T) {
    for _,m:=range []resourceprofile.Mode{resourceprofile.Tiny,resourceprofile.Compact,resourceprofile.Full} {
        s:=newServer()
        s.Resource=m
        s.Call=func(r ctl.Request)(ctl.Response,error) {
            return ctl.Response{OK:true,Output:`[{"key":"nginx","label":"nginx","group":"service","installed":true},{"key":"mariadb","label":"MariaDB","group":"database","installable":true},{"key":"sqlite","label":"SQLite","group":"database","installable":true},{"key":"php-8.4","label":"PHP-FPM 8.4","group":"php","installable":true}]`},nil
        }
        h:=s.Handler()
        c:=cookieNamed(login(h,goodPW),"mpn")
        if c==nil {t.Fatal("login failed")}
        page:=do(h,"GET","/services",nil,cookie(c))
        body:=page.Body.String()
        if page.Code!=200 || !strings.Contains(body,"nginx") {t.Fatalf("services failed: %d",page.Code)}
        for _,marker:=range []string{"/services/mariadb/install","href=\"/email\"","href=\"/notify\"","href=\"/pagespeed\""} {
            if strings.Contains(body,marker)==m.Limited() {t.Errorf("mode %v unexpected visibility %s",m,marker)}
        }
        for _,marker:=range []string{"/services/sqlite/install","/services/php-8.4/install"} {
            if strings.Contains(body,marker)==(m==resourceprofile.Tiny) {t.Errorf("mode %v unexpected visibility %s",m,marker)}
        }
        page=do(h,"GET","/sites/new",nil,cookie(c))
        if strings.Contains(page.Body.String(),"/sites/new?kind=php") == (m==resourceprofile.Tiny) {t.Errorf("mode %v PHP site visibility",m)}
    }
}
