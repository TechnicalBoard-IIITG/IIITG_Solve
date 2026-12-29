"use client";

import { useEffect, useRef } from "react";
import type { editor } from "monaco-editor";
import styles from "./workspace.module.css";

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
      const appearance=()=>{
        const root=document.documentElement;
        const css=getComputedStyle(root);
        const background=css.getPropertyValue("--panel").trim();
        monaco.editor.defineTheme("iiitgsolve",{
          base:root.dataset.theme==="light"?"vs":"vs-dark",inherit:true,rules:[],
          colors:{"editor.background":background,"editorGutter.background":background}
        });
        return {theme:"iiitgsolve",fontFamily:css.getPropertyValue("--mono").trim()};
      };
      widget=monaco.editor.create(host.current,{...appearance(),value:start.current,language,automaticLayout:true,minimap:{enabled:false},
        ariaLabel:"Solution code",tabFocusMode:true,scrollBeyondLastLine:false,fontSize:15,padding:{top:12,bottom:12}});
      themes=new MutationObserver(()=>widget?.updateOptions(appearance()));
      themes.observe(document.documentElement,{attributes:true,attributeFilter:["data-theme","data-code-font"]});
      widget.onDidChangeModelContent(e=>callbacks.current.onChange(widget!.getValue(),
        e.changes.map(c=>({offset:c.rangeOffset,delete_length:c.rangeLength,text:c.text})),
        e.isUndoing?"undo":e.isRedoing?"redo":undefined));
      widget.onDidPaste(e=>callbacks.current.onPaste(widget!.getModel()!.getValueLengthInRange(e.range)));
    }
    load().catch(()=>{if(!disposed)callbacks.current.onError();});
    return ()=>{disposed=true;themes?.disconnect();widget?.dispose();};
  },[language]);
  return <div ref={host} className={styles.codeEditor}/>;
}
