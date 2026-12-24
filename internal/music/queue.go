package music

import (
 "errors"
 "math/rand"
 "sync"
)
type Track struct { Title string; URL string; Duration int; RequestedBy string }
type Queue struct { mu sync.Mutex; items []Track; limit int }
func NewQueue(limit int)*Queue { return &Queue{limit:limit} }
func(q *Queue) Add(t Track)error { q.mu.Lock(); defer q.mu.Unlock(); if len(q.items)>=q.limit{return errors.New("queue is full")};q.items=append(q.items,t);return nil }
func(q *Queue) Pop()(Track,bool){q.mu.Lock();defer q.mu.Unlock();if len(q.items)==0{return Track{},false};t:=q.items[0];q.items=q.items[1:];return t,true}
func(q *Queue) List()[]Track{q.mu.Lock();defer q.mu.Unlock();return append([]Track(nil),q.items...)}
func(q *Queue) Clear(){q.mu.Lock();defer q.mu.Unlock();q.items=nil}
func(q *Queue) Shuffle(){q.mu.Lock();defer q.mu.Unlock();rand.Shuffle(len(q.items),func(i,j int){q.items[i],q.items[j]=q.items[j],q.items[i]})}
func(q *Queue) Remove(pos int)(Track,error){q.mu.Lock();defer q.mu.Unlock();if pos<1||pos>len(q.items){return Track{},errors.New("invalid position")};t:=q.items[pos-1];q.items=append(q.items[:pos-1],q.items[pos:]...);return t,nil}
