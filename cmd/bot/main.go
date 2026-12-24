package main

import (
 "fmt"
 "log"
 "os"
 "os/signal"
 "syscall"
 "sync"
 "strconv"
 "strings"
 "github.com/Mihonarium/discordgo"
 "github.com/thomas-vilte/dave-go/session"
 "github.com/joho/godotenv"
 "github.com/RyotaMarco/City-Pop-Go/internal/music"
)
var players=map[string]*music.Player{}
var playersMu sync.Mutex
func player(id string)*music.Player{playersMu.Lock();defer playersMu.Unlock();p:=players[id];if p==nil{p=music.NewPlayer(100);players[id]=p};return p}
func reply(s *discordgo.Session,i *discordgo.InteractionCreate,msg string){_ = s.InteractionRespond(i.Interaction,&discordgo.InteractionResponse{Type:discordgo.InteractionResponseChannelMessageWithSource,Data:&discordgo.InteractionResponseData{Content:msg}})}
func option(i *discordgo.InteractionCreate)string{if len(i.ApplicationCommandData().Options)>0{return i.ApplicationCommandData().Options[0].StringValue()};return ""}
func main(){
 _=godotenv.Load()
 token:=os.Getenv("DISCORD_TOKEN");if token==""{log.Fatal("DISCORD_TOKEN missing")}
 s,err:=discordgo.New("Bot "+token);if err!=nil{log.Fatal(err)}
 // Discord voice requires DAVE E2EE. The default noop session is rejected with 4017.
 s.DAVESessionCreate=session.CreateFunc()
 s.AddHandler(func(s *discordgo.Session,i *discordgo.InteractionCreate){
 if i.Type!=discordgo.InteractionApplicationCommand||i.GuildID==""{return}
 name:=i.ApplicationCommandData().Name;p:=player(i.GuildID)
 switch name{
 case "play":
  query:=option(i)
  voiceChannel:=""
  guild,err:=s.State.Guild(i.GuildID);if err==nil{for _,vs:=range guild.VoiceStates{if vs.UserID==i.Member.User.ID{voiceChannel=vs.ChannelID;break}}}
  if voiceChannel==""{reply(s,i,"Entre em um canal de voz primeiro.");return}
  // Discord requires an interaction acknowledgement within three seconds.
  if err:=s.InteractionRespond(i.Interaction,&discordgo.InteractionResponse{Type:discordgo.InteractionResponseDeferredChannelMessageWithSource});err!=nil{
   log.Printf("defer play interaction: %v",err);return
  }
  go func(){
   if err:=p.Connect(s,i.GuildID,voiceChannel);err!=nil{
    log.Printf("voice connect: %v",err)
    _,_=s.FollowupMessageCreate(i.Interaction,true,&discordgo.WebhookParams{Content:"Erro de conexão: "+err.Error()});return
   }
   tracks,err:=music.Resolve(query);if err!=nil{
    log.Printf("resolve track: %v",err)
    _,_=s.FollowupMessageCreate(i.Interaction,true,&discordgo.WebhookParams{Content:"Erro: "+err.Error()});return
   }
   added:=0;for _,t:=range tracks{t.RequestedBy=i.Member.User.Username;if p.Enqueue(t)==nil{added++}}
   _,_=s.FollowupMessageCreate(i.Interaction,true,&discordgo.WebhookParams{Content:fmt.Sprintf("🎵 %d música(s) adicionada(s).",added)})
  }()
 case "skip":if err:=p.Skip();err!=nil{reply(s,i,err.Error())}else{reply(s,i,"⏭️ Pulando.")}
 case "pause":if err:=p.Pause(true);err!=nil{reply(s,i,err.Error())}else{reply(s,i,"⏸️ Pausado.")}
 case "resume":if err:=p.Pause(false);err!=nil{reply(s,i,err.Error())}else{reply(s,i,"▶️ Retomado.")}
 case "stop":p.Stop();reply(s,i,"⏹️ Parado e desconectado.")
 case "now":if t,ok:=p.Now();ok{reply(s,i,"🎶 "+t.Title)}else{reply(s,i,"Nada tocando.")}
 case "queue":tracks:=p.Queue.List();if len(tracks)==0{reply(s,i,"Fila vazia.");return};lines:=[]string{};for j,t:=range tracks{if j>=15{break};lines=append(lines,fmt.Sprintf("%d. %s",j+1,t.Title))};reply(s,i,strings.Join(lines,"\n"))
 case "shuffle":
  mode:=option(i)
  switch mode {
  case "on":p.Queue.SetShuffle(true);reply(s,i,"🔀 Aleatório ativado. Próximas músicas serão sorteadas.")
  case "off":p.Queue.SetShuffle(false);reply(s,i,"➡️ Aleatório desativado. Músicas restantes seguem a ordem da playlist.")
  case "status":if p.Queue.ShuffleEnabled(){reply(s,i,"🔀 Aleatório: ativado.")}else{reply(s,i,"➡️ Aleatório: desativado.")}
  default:reply(s,i,"Escolha on, off ou status.")
  }
 case "clear":p.Queue.Clear();reply(s,i,"🧹 Fila limpa.")
 case "remove":n,e:=strconv.Atoi(option(i));if e!=nil{reply(s,i,"Posição inválida.");return};t,e:=p.Queue.Remove(n);if e!=nil{reply(s,i,e.Error())}else{reply(s,i,"Removida: "+t.Title)}
 }
 })
 if err=s.Open();err!=nil{log.Fatal(err)};defer s.Close()
 commands:=[]*discordgo.ApplicationCommand{}
 for _,name:=range []string{"play","skip","pause","resume","stop","now","queue","shuffle","clear","remove"}{
  cmd:=&discordgo.ApplicationCommand{Name:name,Description:"City Pop music: "+name}
  if name=="play"{cmd.Options=[]*discordgo.ApplicationCommandOption{{Type:discordgo.ApplicationCommandOptionString,Name:"query",Description:"YouTube URL, playlist or search",Required:true}}}
  if name=="shuffle"{cmd.Options=[]*discordgo.ApplicationCommandOption{{Type:discordgo.ApplicationCommandOptionString,Name:"mode",Description:"Ativar, desativar ou consultar o modo aleatório",Required:true,Choices:[]*discordgo.ApplicationCommandOptionChoice{{Name:"Ativar",Value:"on"},{Name:"Desativar",Value:"off"},{Name:"Status",Value:"status"}}}}}
  if name=="remove"{cmd.Options=[]*discordgo.ApplicationCommandOption{{Type:discordgo.ApplicationCommandOptionString,Name:"position",Description:"Queue position",Required:true}}}
  commands=append(commands,cmd)
 }
 guildID:=os.Getenv("DISCORD_GUILD_ID")
 for _,cmd:=range commands{if _,err=s.ApplicationCommandCreate(s.State.User.ID,guildID,cmd);err!=nil{log.Printf("register %s: %v",cmd.Name,err)}}
 log.Println("City Pop online. Press Ctrl+C to stop.")
 stop := make(chan os.Signal,1)
 signal.Notify(stop,os.Interrupt,syscall.SIGTERM)
 <-stop
 log.Println("Shutting down music sessions...")
 playersMu.Lock()
 active:=make([]*music.Player,0,len(players))
 for _,p:=range players {active=append(active,p)}
 playersMu.Unlock()
 for _,p:=range active {p.Stop()}
}
