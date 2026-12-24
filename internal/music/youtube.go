package music

import (
 "context"
 "encoding/json"
 "errors"
 "os/exec"
 "strings"
 "time"
)
type metadata struct { Title string `json:"title"`; WebpageURL string `json:"webpage_url"`; Duration int `json:"duration"`; Entries []metadata `json:"entries"` }
func command(ctx context.Context,args ...string)(string,error){b,e:=exec.CommandContext(ctx,"yt-dlp",args...).CombinedOutput();if e!=nil{return "",errors.New("yt-dlp: "+strings.TrimSpace(string(b)))};return strings.TrimSpace(string(b)),nil}
func Resolve(query string)([]Track,error){
 query=strings.TrimSpace(query);if query=="" {return nil,errors.New("empty query")}
 if !strings.HasPrefix(query,"https://")&&!strings.HasPrefix(query,"http://"){query="ytsearch1:"+query}
 ctx,cancel:=context.WithTimeout(context.Background(),45*time.Second);defer cancel()
 out,err:=command(ctx,"--dump-single-json","--flat-playlist","--playlist-end","25","--no-warnings","--no-call-home",query);if err!=nil{return nil,err}
 var m metadata;if err=json.Unmarshal([]byte(out),&m);err!=nil{return nil,err}
 entries:=m.Entries;if len(entries)==0{entries=[]metadata{m}}
 tracks:=make([]Track,0,len(entries))
 for _,e:=range entries{url:=e.WebpageURL;if url==""{continue};if !strings.HasPrefix(url,"http"){url="https://www.youtube.com/watch?v="+url};tracks=append(tracks,Track{Title:e.Title,URL:url,Duration:e.Duration})}
 if len(tracks)==0{return nil,errors.New("no playable results")};return tracks,nil
}
func StreamURL(pageURL string)(string,error){
 ctx,cancel:=context.WithTimeout(context.Background(),35*time.Second);defer cancel()
 out,err:=command(ctx,"-f","bestaudio/best","--no-playlist","--get-url","--no-warnings",pageURL)
 if err!=nil{return "",err};parts:=strings.Split(out,"\n");if len(parts)==0||parts[0]==""{return "",errors.New("no audio stream")};return parts[0],nil
}
