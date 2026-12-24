package music

import (
 "context"
 "errors"
 "io"
 "log"
 "sync"
 "time"
 "github.com/Mihonarium/discordgo"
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
func(p *Player) Enqueue(t Track)error{
 p.mu.Lock()
 defer p.mu.Unlock()
 if err:=p.Queue.Add(t);err!=nil{return err}
 log.Printf("queued: %q (pending=%d)",t.Title,len(p.Queue.List()))
 if p.current==nil && p.voice!=nil {go p.next()}
 return nil
}
func(p *Player) next(){
 p.mu.Lock()
 if p.current!=nil||p.voice==nil{p.mu.Unlock();return}
 t,ok:=p.Queue.Pop();if !ok{p.mu.Unlock();return}
 p.current=&t;p.generation++;generation:=p.generation
 ctx,cancel:=context.WithCancel(context.Background());p.cancel=cancel;vc:=p.voice;p.mu.Unlock()
 go p.play(ctx,vc,t,generation)
}
func(p *Player) play(ctx context.Context,vc *discordgo.VoiceConnection,t Track,generation uint64){
 log.Printf("play start: %q url=%s",t.Title,t.URL)
 defer func(){
  p.mu.Lock()
  shouldNext:=p.generation==generation
  if shouldNext {p.current=nil;p.cancel=nil;p.paused=false}
  p.mu.Unlock()
  log.Printf("play finished: %q advance=%v",t.Title,shouldNext)
  if shouldNext {p.next()}
 }()
 ytCtx,stopYt:=context.WithCancel(ctx)
 defer stopYt()
 yt:=AudioCommand(ytCtx,t.URL)
 audio,err:=yt.StdoutPipe()
 if err!=nil {log.Printf("yt-dlp pipe for %q: %v",t.Title,err);return}
 if err:=yt.Start();err!=nil {log.Printf("yt-dlp start for %q: %v",t.Title,err);return}
 defer func(){stopYt();if err:=yt.Wait();err!=nil && ctx.Err()==nil {log.Printf("yt-dlp exit for %q: %v",t.Title,err)}}()
 opts:=*dca.StdEncodeOptions
 opts.RawOutput=true;opts.Bitrate=96;opts.Application="audio"
 enc,err:=dca.EncodeMem(audio,&opts)
 if err!=nil {log.Printf("encode for %q: %v",t.Title,err);return}
 defer func(){_=enc.Stop();enc.Cleanup()}()
 dec:=dca.NewDecoder(enc)
 if err:=vc.Speaking(true);err!=nil {log.Printf("speaking for %q: %v",t.Title,err)}
 defer vc.Speaking(false)
 ticker:=time.NewTicker(20*time.Millisecond);defer ticker.Stop()
 frames:=0
 for {
  select {case <-ctx.Done():log.Printf("play canceled: %q",t.Title);return;default:}
  p.mu.Lock();paused:=p.paused;p.mu.Unlock()
  if paused {select {case <-ctx.Done():return;case <-time.After(100*time.Millisecond):continue}}
  frame,err:=dec.OpusFrame()
  if err!=nil {
   if errors.Is(err,io.EOF) {log.Printf("audio EOF: %q frames=%d",t.Title,frames)} else {log.Printf("opus frame for %q after %d frames: %v",t.Title,frames,err)}
   if e:=enc.Error();e!=nil {log.Printf("ffmpeg for %q: %v: %s",t.Title,e,enc.FFMPEGMessages())}
   return
  }
  select {case <-ctx.Done():return;case <-ticker.C:}
  select {case <-ctx.Done():return;case vc.OpusSend<-frame:frames++}
 }
}
func(p *Player) Skip()error{p.mu.Lock();if p.current==nil{p.mu.Unlock();return errors.New("nothing playing")};cancel:=p.cancel;p.mu.Unlock();if cancel!=nil{cancel()};return nil}
func(p *Player) Pause(value bool)error{p.mu.Lock();defer p.mu.Unlock();if p.current==nil{return errors.New("nothing playing")};p.paused=value;return nil}
func(p *Player) Now()(*Track,bool){p.mu.Lock();defer p.mu.Unlock();if p.current==nil{return nil,false};t:=*p.current;return &t,true}
func(p *Player) Stop(){p.mu.Lock();p.generation++;cancel:=p.cancel;p.current=nil;p.cancel=nil;p.paused=false;vc:=p.voice;p.voice=nil;p.mu.Unlock();p.Queue.Clear();if cancel!=nil{cancel()};if vc!=nil{_ = vc.Disconnect()}}
