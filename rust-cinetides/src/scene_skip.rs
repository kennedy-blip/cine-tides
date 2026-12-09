pub fn histogram_distance(a: &[u32], b: &[u32]) -> u64 { if a.len()!=b.len(){return 0;} a.iter().zip(b).map(|(x,y)| x.abs_diff(*y) as u64).sum() }
pub fn detect_cuts(frames: &[Vec<u32>], threshold:u64)->Vec<usize>{(1..frames.len()).filter(|i|histogram_distance(&frames[i-1],&frames[*i])>threshold).collect()}
