"use strict";
const SOF = new Set([0xc0,0xc2]);
const table = Uint32Array.from({length:256},(_,x)=>{for(let k=0;k<8;k++)x=(x>>>1)^((x&1)?0xedb88320:0);return x>>>0});
function crc32(d){let c=0xffffffff;for(const v of d)c=(c>>>8)^table[(c^v)&255];return (c^0xffffffff)>>>0}
function jpegEnd(d,start){
 let i=start+2, components=0, scanned=false;
 const int16=(n)=>(d[n]<<8)|d[n+1];
 while(i<d.length){
  if(d[i]!==255)return 0;
  while(d[i]===255)i++;
  if(i>=d.length)return 0;
  const m=d[i++];
  if(m===0xd9)return scanned?i:0;
  if(!SOF.has(m)&&![0xc4,0xda,0xdb,0xdd,0xfe].includes(m)&&!(m>=0xe0&&m<=0xef))return 0;
  if(i+2>d.length)return 0;
  const n=int16(i), end=i+n;
  if(n<2||end>d.length)return 0;
  if(SOF.has(m)){
   if(components||n<8)return 0;components=d[i+7];
   if(components<1||components>4||n!==8+3*components||!int16(i+3)||!int16(i+5))return 0;
  }
  if(m!==0xda){i=end;continue}
  if(!components||n<6||!d[i+2]||d[i+2]>components||n!==6+2*d[i+2])return 0;
  let j=end, next=false;
  while(j<d.length){
   const at=d.indexOf(255,j);if(at<0)return 0;
   j=at+1;while(d[j]===255)j++;
   if(j>=d.length)return 0;
   if(d[j]===0||(d[j]>=0xd0&&d[j]<=0xd7)){j++;continue}
   if(at===end)return 0;
   i=at;next=true;break;
  }
  if(!next)return 0;
  scanned=true;
 }
 return 0;
}
function find(data){
 const found=[];let i=0, attempts=0;
 while((i=data.indexOf(255,i))>=0){
  if(data[i+1]!==216){i++;continue}
  if(++attempts>10000)throw Error("candidates");
  const end=jpegEnd(data,i);
  if(!end){i+=2;continue}
  found.push([i,data.subarray(i,end)]);i=end;
 }
 return found;
}
function zip(found){
 const items=[], center=[];
 let offset=0, centralLength=0;
 const hdr=(length,magic)=>{const b=new Uint8Array(length),v=new DataView(b.buffer);v.setUint32(0,magic,true);return [b,v]};
 for(const [start,data] of found){
  const filename=new TextEncoder().encode("foto-"+start.toString(16).padStart(12,"0")+".jpg"), crc=crc32(data);
  const [b,v]=hdr(30,0x04034b50), [c,cv]=hdr(46,0x02014b50);
  v.setUint16(4,20,true);v.setUint16(12,33,true);v.setUint32(14,crc,true);v.setUint32(18,data.length,true);v.setUint32(22,data.length,true);v.setUint16(26,filename.length,true);
  cv.setUint16(4,20,true);cv.setUint16(6,20,true);cv.setUint16(14,33,true);cv.setUint32(16,crc,true);cv.setUint32(20,data.length,true);cv.setUint32(24,data.length,true);cv.setUint16(28,filename.length,true);cv.setUint32(42,offset,true);
  items.push(b,filename,data);center.push(c,filename);offset+=b.length+filename.length+data.length;centralLength+=c.length+filename.length;
 }
 const [end,v]=hdr(22,0x06054b50);v.setUint16(8,found.length,true);v.setUint16(10,found.length,true);v.setUint32(12,centralLength,true);v.setUint32(16,offset,true);
 return new Blob([...items,...center,end],{type:"application/zip"});
}
self.onmessage=({data})=>{
 try{
  const found=find(new Uint8Array(data));
  self.postMessage({count:found.length,blob:found.length?zip(found):null});
 }catch{self.postMessage({error:"scanErr"})}
};
