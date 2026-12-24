package music

import (
 "context"
 "errors"
 "sync"
 "time"
 "github.com/bwmarrin/discordgo"
 "github.com/jonas747/dca/v2"
)
type Player struct {
 mu sync.Mutex
 Queue *Queue
 voice *discordgo.VoiceConnection
 current *Track
 cancel context.CancelFunc
 generation uint64
 paused bool
}
func NewPlayer(limit int)*Player{return &Player{Queue:NewQueue(limit)}}
func(p *Player) Connect(s *discordgo.Session,guildID,channelID string)error{
 p.mu.Lock();defer p.mu.Unlock()
 if p.voice!=nil{return nil}
 vc,err:=s.ChannelVoiceJoin(guildID,channelID,false,true);if err!=nil{return err};p.voice=vc;return nil
}
func(p *Player) Enqueue(t Track)error{if err:=p.Queue.Add(t);err!=nil{return err};p.mu.Lock();idle:=p.current==nil;p.mu.Unlock();if idle{go p.next()};return nil}
func(p *Player) next(){
 p.mu.Lock()
 if p.current!=nil||p.voice==nil{p.mu.Unlock();return}
 t,ok:=p.Queue.Pop();if !ok{p.mu.Unlock();return}
 p.current=&t;p.generation++;generation:=p.generation
 ctx,cancel:=context.WithCancel(context.Background());p.cancel=cancel;vc:=p.voice;p.mu.Unlock()
 go p.play(ctx,vc,t,generation)
}
func(p *Player) play(ctx context.Context,vc *discordgo.VoiceConnection,t Track,generation uint64){
 defer func(){p.mu.Lock();if p.generation==generation{p.current=nil;p.cancel=nil;p.paused=false};shouldNext:=p.generation==generation;p.mu.Unlock();if shouldNext{p.next()}}()
 stream,err:=StreamURL(t.URL);if err!=nil{return}
 opts:=dca.StdEncodeOptions;opts.RawOutput=true;opts.Bitrate=96;opts.Application="audio"
 enc,err:=dca.EncodeFile(stream,opts);if err!=nil{return};defer enc.Cleanup()
 dec:=dca.NewDecoder(enc)
 _=vc.Speaking(true);defer vc.Speaking(false)
 ticker:=time.NewTicker(20*time.Millisecond);defer ticker.Stop()
 for{
  select{case <-ctx.Done():return;default:}
  p.mu.Lock();paused:=p.paused;p.mu.Unlock()
  if paused{select{case <-ctx.Done():return;case <-time.After(100*time.Millisecond):continue}}
  frame,err:=dec.OpusFrame();if err!=nil{return}
  select{case <-ctx.Done():return;case <-ticker.C:}
  select{case <-ctx.Done():return;case vc.OpusSend<-frame:}
 }
}
func(p *Player) Skip()error{p.mu.Lock();if p.current==nil{p.mu.Unlock();return errors.New("nothing playing")};cancel:=p.cancel;p.mu.Unlock();if cancel!=nil{cancel()};return nil}
func(p *Player) Pause(value bool)error{p.mu.Lock();defer p.mu.Unlock();if p.current==nil{return errors.New("nothing playing")};p.paused=value;return nil}
func(p *Player) Now()(*Track,bool){p.mu.Lock();defer p.mu.Unlock();if p.current==nil{return nil,false};t:=*p.current;return &t,true}
func(p *Player) Stop(){p.mu.Lock();p.generation++;cancel:=p.cancel;p.current=nil;p.cancel=nil;p.paused=false;vc:=p.voice;p.voice=nil;p.mu.Unlock();p.Queue.Clear();if cancel!=nil{cancel()};if vc!=nil{_ = vc.Disconnect()}}
