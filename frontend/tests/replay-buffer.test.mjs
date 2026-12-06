import test from "node:test";
import assert from "node:assert/strict";
import { ReplayBuffer } from "../app/daily/[id]/replay-buffer.ts";
import { plainChange } from "../app/daily/[id]/replay-events.ts";

test("offline retries preserve the sealed head while later edits accumulate",async()=>{
 const saved=new Map();
 Object.defineProperty(globalThis,"sessionStorage",{configurable:true,value:{
 getItem:k=>saved.get(k)??null,setItem:(k,v)=>saved.set(k,v),removeItem:k=>saved.delete(k)
 }});
 const requests=[];
 let online=false;
 globalThis.fetch=async(_,request)=>{
 requests.push(request.body);
 if(!online)throw Error("offline");
 const batch=JSON.parse(request.body);
 return {ok:true,json:async()=>({last_seq:batch.events.at(-1).seq})};
 };
 const models={python:"😀",cpp:""};
 const buffer=new ReplayBuffer("id","student","csrf");
 buffer.snapshots(models);
 await buffer.flush();
 buffer.capture({kind:"offline"},models);
 assert.equal(buffer.ack,0);
 const resumed=new ReplayBuffer("id","student","csrf");
 online=true;await resumed.flush();
 assert.equal(requests[0],requests[1]);
 assert.equal(requests[0],requests[2]);
 assert.equal(resumed.ack,3);
 assert.equal(saved.size,0);
});

test("plain-text replacement preserves surrogate pairs and combining marks",()=>{
 for(const [before,after] of [["😀a","😃a"],["hi","hi🌍"],["x😀é","😀é"],["😀",""]]){
 const [c]=plainChange(before,after);
 assert.equal(before.slice(0,c.offset)+c.text+before.slice(c.offset+c.delete_length),after);
 assert.equal(c.text.isWellFormed(),true);
 }
});
