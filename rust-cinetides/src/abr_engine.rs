#[derive(Clone,Copy,Debug)] pub struct Rendition{pub label:&'static str,pub mbps:f64}
pub fn ewma(samples:&[f64])->f64{samples.iter().fold(0.0,|acc,x|acc*0.7+x*0.3)}
pub fn pick_rendition(samples:&[f64],buffer_seconds:f64,data_saver:bool)->Rendition{let ladder=[Rendition{label:"480p",mbps:1.0},Rendition{label:"720p",mbps:2.5},Rendition{label:"1080p",mbps:5.0},Rendition{label:"4K",mbps:15.0}];if data_saver{return ladder[0]}let ceiling=ewma(samples)*0.7;*ladder.iter().rev().find(|r|r.mbps<=ceiling&&(buffer_seconds>8.0||r.mbps<=2.5)).unwrap_or(&ladder[0])}
