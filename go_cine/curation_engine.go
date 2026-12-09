package curation

import "sort"
type Title struct { ID string `json:"id"`; Genres []string `json:"genres"` }
type Ranked struct { Title Title; Score int }
func MoreLikeThis(seed Title,catalog []Title) []Title { ranked:=make([]Ranked,0,len(catalog));for _,item:=range catalog{if item.ID==seed.ID{continue};score:=0;for _,a:=range seed.Genres{for _,b:=range item.Genres{if a==b{score++}}};ranked=append(ranked,Ranked{item,score})};sort.SliceStable(ranked,func(i,j int)bool{return ranked[i].Score>ranked[j].Score});out:=make([]Title,0,len(ranked));for _,item:=range ranked{out=append(out,item.Title)};return out }