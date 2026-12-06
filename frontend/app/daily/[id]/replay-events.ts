export type Model = "cpp" | "python";
export type Change = {offset:number; delete_length:number; text:string};
export type ReplayEvent =
 | {kind:"snapshot";model:Model;source:string}
 | {kind:"edit";model:Model;changes:Change[];cause?:"undo"|"redo"}
 | {kind:"paste";model:Model;length:number}
 | {kind:"language"|"run";model:Model}
 | {kind:"submit";model:Model;attempt:string}
 | {kind:"focus"|"blur"|"visible"|"hidden"|"online"|"offline"|"gap"};

// DOM selections and Monaco offsets both count UTF-16 code units.
export function plainChange(before:string,after:string):Change[] {
 let start=0,oldEnd=before.length,newEnd=after.length;
 while(start<oldEnd && start<newEnd && before[start]===after[start]) start++;
 // Keep surrogate pairs together so JSON can transport replacement text exactly.
 if(start>0 && /[\uD800-\uDBFF]/.test(before[start-1])) start--;
 while(oldEnd>start && newEnd>start && before[oldEnd-1]===after[newEnd-1]){oldEnd--;newEnd--;}
 if(newEnd<after.length && /[\uDC00-\uDFFF]/.test(after[newEnd])){oldEnd++;newEnd++;}
 return [{offset:start,delete_length:oldEnd-start,text:after.slice(start,newEnd)}];
}
