"use client";

import { useEffect, useRef } from "react";
import type { editor } from "monaco-editor";

import type {Change} from "./replay-events";

type Props={language:string; initial:string; onChange:(value:string,changes:Change[],cause?:"undo"|"redo")=>void; onPaste:(length:number)=>void; onError:()=>void};
export default function CodeEditor({language, initial, onChange, onPaste, onError}:Props) {
  const host=useRef<HTMLDivElement>(null);
  const start=useRef(initial);
  const callbacks=useRef({onChange,onPaste,onError});
  callbacks.current={onChange,onPaste,onError};
  useEffect(()=>{
    let disposed=false;
    let themes:MutationObserver|undefined;
    let widget:editor.IStandaloneCodeEditor|undefined;
    async function load(){
      const monaco=await import("monaco-editor/editor/editor.api.js");
      await Promise.all([import("monaco-editor/languages/definitions/python/register.js"),
                         import("monaco-editor/languages/definitions/cpp/register.js")]);
      if(disposed||!host.current)return;
      self.MonacoEnvironment={getWorker:()=>new Worker(new URL("monaco-editor/editor/editor.worker.js",import.meta.url),{type:"module"})};
      const theme=()=>document.documentElement.dataset.theme==="light"?"vs":"vs-dark";
      themes=new MutationObserver(()=>monaco.editor.setTheme(theme()));
      themes.observe(document.documentElement,{attributes:true,attributeFilter:["data-theme"]});
      widget=monaco.editor.create(host.current,{theme:theme(),value:start.current,language,automaticLayout:true,minimap:{enabled:false},
        ariaLabel:"Solution code",tabFocusMode:true,scrollBeyondLastLine:false,fontSize:15});
      widget.onDidChangeModelContent(e=>callbacks.current.onChange(widget!.getValue(),
        e.changes.map(c=>({offset:c.rangeOffset,delete_length:c.rangeLength,text:c.text})),
        e.isUndoing?"undo":e.isRedoing?"redo":undefined));
      widget.onDidPaste(e=>callbacks.current.onPaste(widget!.getModel()!.getValueLengthInRange(e.range)));
    }
    load().catch(()=>{if(!disposed)callbacks.current.onError();});
    return ()=>{disposed=true;themes?.disconnect();widget?.dispose();};
  },[language]);
  return <div ref={host} style={{height:"22rem",border:"1px solid var(--line)"}}/>;
}
