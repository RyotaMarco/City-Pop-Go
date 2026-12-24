package music

import "testing"

func TestQueueFIFO(t *testing.T) {
 q:=NewQueue(2)
 if err:=q.Add(Track{Title:"A"});err!=nil{t.Fatal(err)}
 if err:=q.Add(Track{Title:"B"});err!=nil{t.Fatal(err)}
 if err:=q.Add(Track{Title:"C"});err==nil{t.Fatal("expected full queue error")}
 a,ok:=q.Pop();if !ok||a.Title!="A"{t.Fatalf("first=%+v ok=%v",a,ok)}
 b,ok:=q.Pop();if !ok||b.Title!="B"{t.Fatalf("second=%+v ok=%v",b,ok)}
 if _,ok=q.Pop();ok{t.Fatal("expected empty queue")}
}
func TestRemove(t *testing.T){
 q:=NewQueue(3);_ = q.Add(Track{Title:"A"});_ = q.Add(Track{Title:"B"})
 if _,err:=q.Remove(0);err==nil{t.Fatal("expected invalid position")}
 got,err:=q.Remove(2);if err!=nil||got.Title!="B"{t.Fatalf("got=%+v err=%v",got,err)}
 if len(q.List())!=1{t.Fatal("wrong queue length")}
}
