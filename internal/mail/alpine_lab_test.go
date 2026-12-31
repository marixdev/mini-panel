package mail

import (
 "os"
 "testing"

 "mpn/internal/distro"
 "mpn/internal/executor"
)

func TestAlpineMailLabConfigure(t *testing.T) {
 if os.Getenv("MPN_ALPINE_MAIL_LAB")!="1" {t.Skip("isolated container only")}
 if distro.HostFamily()!=distro.Alpine || os.Geteuid()!=0 {t.Fatal("requires Alpine root container")}
 s:=goodState(t)
 s.Host="mail.example.test"
 s.Domains=[]string{"example.test"}
 s.Users[0].Address="ten@example.test"
 key:=s.Keys["example.com"]
 s.Keys=map[string]string{"example.test":key}
 s.Aliases=map[string][]string{"info@example.test":{"ten@example.test"}}
 pk,err:=AlpineMailPackagesPlan(s.Host);if err!=nil{t.Fatal(err)}
 if err=executor.Apply(pk,&executor.OS{Out:os.Stdout},os.Stdout);err!=nil{t.Fatal(err)}
 setup,err:=AlpineMailSetupPlan(s);if err!=nil{t.Fatal(err)}
 if err=executor.Apply(setup,&executor.OS{Out:os.Stdout},os.Stdout);err!=nil{t.Fatal(err)}
}

func TestAlpineMailLabStop(t *testing.T) {
 if os.Getenv("MPN_ALPINE_MAIL_LAB")!="1" {t.Skip("isolated container only")}
 if distro.HostFamily()!=distro.Alpine || os.Geteuid()!=0 {t.Fatal("requires Alpine root container")}
 if err:=executor.Apply(AlpineMailOffPlan(),&executor.OS{Out:os.Stdout},os.Stdout);err!=nil{t.Fatal(err)}
}
