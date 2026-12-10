import type {Model,ReplayEvent} from "./replay-events";

type Entry=ReplayEvent & {seq:number; elapsed_ms:number};
type Batch={first_seq:number;events:Entry[]};
type State={ack:number;next:number;batches:Batch[];sealed:boolean};
const prefix="iiitgsolve:replay:";
const limit=384*1024;
const bytes=(value:unknown)=>new TextEncoder().encode(JSON.stringify(value)).length;

export class ReplayBuffer {
 private state:State;
 private busy=false;
 private start=performance.now();
 private timer:ReturnType<typeof setInterval>|undefined;
 private key:string;
 private cacheBytes=0;
 readonly id:string;
 private csrf:string;
 constructor(id:string,account:string,csrf:string){
   this.id=id;
   this.csrf=csrf;
   this.key=prefix+account+":"+id;
   this.state={ack:0,next:1,batches:[],sealed:false};
   try{const saved=sessionStorage.getItem(this.key);if(saved)this.state=JSON.parse(saved);}catch{}
   this.cacheBytes=bytes(this.state.batches);
 }
 get ack(){return this.state.ack;}
 private save(){try{
   if(this.state.batches.length)sessionStorage.setItem(this.key,JSON.stringify(this.state));
   else sessionStorage.removeItem(this.key);
 }catch{/* In-memory retries still work when storage is unavailable. */}}
 private append(event:ReplayEvent){
   const entry={...event,seq:this.state.next++,elapsed_ms:Math.max(0,Math.round(performance.now()-this.start))};
   const size=bytes(entry);
   if(size>limit-1024)return false;
   const batches=this.state.batches;
   let tail=batches[batches.length-1];
   if(!tail || (batches.length===1 && this.state.sealed) || tail.events.length>=64 ||
       bytes(tail)+size+16>limit || tail.first_seq+tail.events.length!==entry.seq){
     tail={first_seq:entry.seq,events:[]};batches.push(tail);
   }
   tail.events.push(entry);this.cacheBytes+=size+8;return true;
 }
 capture(event:ReplayEvent,sources:Record<string,string>){
   const kept=this.append(event);
   const overflow=this.cacheBytes>1024*1024;
   if(overflow || !kept){
     // The first batch may already be committed while its acknowledgement is in flight.
     if(overflow){this.state.batches=this.state.sealed?this.state.batches.slice(0,1):[];this.cacheBytes=bytes(this.state.batches);}
     this.append({kind:"gap"});
   }
   if(overflow || !kept || this.state.next%100===0)this.snapshots(sources);
   this.save();
   if(this.state.batches.length>1)void this.flush();
 }
 snapshots(sources:Record<string,string>){
   for(const model of ["python","cpp"] as Model[]){
     const event:ReplayEvent={kind:"snapshot",model,source:sources[model]??""};
     if(!this.append(event))this.append({kind:"gap"});
   }
   this.save();
 }
 async flush(){
   if(this.busy)return;
   this.busy=true;
   try{
     while(this.state.batches.length){
       const head=this.state.batches[0];
       this.state.sealed=true;this.save();
       const res=await fetch("/api/v1/replay/"+this.id+"/batches",{method:"POST",
         headers:{"Content-Type":"application/json","X-CSRF-Token":this.csrf},body:JSON.stringify(head),
         signal:AbortSignal.timeout(10000)});
       if(!res.ok)return;
       const {last_seq}=await res.json();
       if(last_seq!==head.first_seq+head.events.length-1)return;
       this.state.ack=last_seq;this.state.batches.shift();this.state.sealed=false;
       this.cacheBytes=bytes(this.state.batches);this.save();
     }
   }catch{/* The sealed head is retried byte-for-byte. */}finally{this.busy=false;}
 }
 begin(){this.timer=setInterval(()=>void this.flush(),2500);window.addEventListener("online",this.retry);}
 private retry=()=>{void this.flush();};
 stop(){clearInterval(this.timer);window.removeEventListener("online",this.retry);void this.flush();}
}

// Finish abandoned tab-local uploads after a page navigation or a reload.
export function recoverUploads(account:string,csrf:string,except?:string){
 const keyPrefix=prefix+account+":";
 const pending:ReplayBuffer[]=[];
 try{for(const key of Object.keys(sessionStorage)){
   if(key.startsWith(keyPrefix) && key.slice(keyPrefix.length)!==except)
     pending.push(new ReplayBuffer(key.slice(keyPrefix.length),account,csrf));
 }}catch{}
 for(const upload of pending){void upload.flush();upload.begin();}
 return ()=>pending.forEach(upload=>upload.stop());
}
