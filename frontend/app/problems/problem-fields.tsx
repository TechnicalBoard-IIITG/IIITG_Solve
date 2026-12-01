import styles from "./problem-fields.module.css";

export const initialManifest = {
  title: "", statement: "", constraints: "", provenance: "", editorial: "",
  reference_source: "", oracle_source: "",
  division: "junior", difficulty: "easy", topics: [""], interface: "stdin",
  limits: { time_ms: 2000, memory_mib: 128, output_bytes: 4096 },
  templates: { python: { starter: "", wrapper: "" }, cpp: { starter: "", wrapper: "" } },
  cases: ["example", "hidden", "boundary"].map(kind => ({ kind, input: "", expected: "" })),
};
type Manifest = typeof initialManifest;
type Props = { value: Manifest; onChange: (next: Manifest) => void; readOnly: boolean };

export default function ProblemFields({ value, onChange, readOnly }: Props) {
  function update<K extends keyof Manifest>(key: K, next: Manifest[K]) {
    onChange({ ...value, [key]: next });
  }
  const textFields = { statement: "Statement", constraints: "Constraints", provenance: "Source and licence", editorial: "Editorial" };
  const limits = { time_ms: "Time (ms)", memory_mib: "Memory (MiB)", output_bytes: "Output (bytes)" };
  return <fieldset disabled={readOnly} className={styles.editor}>
    <legend>Problem details</legend>
    <label>Title<input value={value.title} maxLength={160} onChange={e => update("title", e.target.value)} /></label>
    <div className={styles.row}>{(["division", "difficulty", "interface"] as const).map(key => {
      const options = { division: ["junior", "senior"], difficulty: ["easy", "medium", "hard"], interface: ["stdin", "function"] };
      return <label key={key}>{key[0].toUpperCase() + key.slice(1)}<select value={value[key]} onChange={e => update(key, e.target.value)}>
        {options[key].map(option => <option key={option}>{option}</option>)}</select></label>;
    })}</div>
    <label>Topics (comma-separated)<input value={value.topics.join(",")} onChange={e => update("topics", e.target.value.split(","))} /></label>
    {(Object.keys(textFields) as (keyof typeof textFields)[]).map(key => <label key={key}>{textFields[key]}
      <textarea rows={3} value={value[key]} onChange={e => update(key, e.target.value)} /></label>)}
    <div className={styles.row}>{(Object.keys(limits) as (keyof typeof limits)[]).map(key => <label key={key}>{limits[key]}
      <input type="number" min={1} value={value.limits[key]} onChange={e => update("limits", { ...value.limits, [key]: Number(e.target.value) })} /></label>)}</div>
    <fieldset><legend>Test cases</legend>
      {value.cases.map((c, i) => {
        const edit = (field: keyof typeof c, text: string) => update("cases",value.cases.map((item,j) => i===j ? {...c,[field]:text} : item));
        return <fieldset key={i}><legend>Case {i+1}</legend>
          <label>Visibility and purpose<select value={c.kind} onChange={e => edit("kind",e.target.value)}>
            {["example","hidden","boundary"].map(kind => <option key={kind}>{kind}</option>)}</select></label>
          <div className={styles.row}>{(["input","expected"] as const).map(key => <label key={key}>{key === "input" ? "Input" : "Expected output"}
            <textarea value={c[key]} onChange={e => edit(key,e.target.value)} /></label>)}</div>
          {!readOnly && <button onClick={() => update("cases",value.cases.filter((_,j) => i!==j))}>Remove case {i+1}</button>}
        </fieldset>;
      })}
      {!readOnly && <button onClick={() => update("cases",[...value.cases,{kind:"hidden",input:"",expected:""}])}>Add test case</button>}
    </fieldset>
    {(["python","cpp"] as const).map(lang => <fieldset key={lang}><legend>{lang === "cpp" ? "C++" : "Python"}</legend>
      {(["starter","wrapper"] as const).map(key => <label key={key}>{key === "starter" ? "Starter code" : "Private wrapper (required for function problems)"}
        <textarea rows={3} value={value.templates[lang][key]} onChange={e => update("templates", {...value.templates,
          [lang]: {...value.templates[lang],[key]:e.target.value}})} /></label>)}
    </fieldset>)}
    {(["reference_source","oracle_source"] as const).map(key => <label key={key}>{key === "reference_source" ? "Reference solution source" : "Brute-force oracle source"}
      <textarea rows={5} value={value[key]} onChange={e => update(key,e.target.value)} /></label>)}
  </fieldset>;
}
