const choices = {
  theme: ["dark", "light"],
  font: ["system", "mono", "serif"],
  codeFont: ["consolas", "courier"],
};

type Preference = keyof typeof choices;
const prefix = "iiitgsolve:";

// Runs in the document head. Never interpolate values from storage into the script.
export const appearanceScript = `for(const [name, options] of Object.entries(${JSON.stringify(choices)})){
  let value;
  try { value = localStorage.getItem("${prefix}" + name); } catch {}
  document.documentElement.dataset[name] = options.includes(value) ? value : options[0];
}`;

export function readAppearance() {
  const { theme, font, codeFont } = document.documentElement.dataset;
  return { theme: theme ?? choices.theme[0], font: font ?? choices.font[0], codeFont: codeFont ?? choices.codeFont[0] };
}

export function setPreference(key: Preference, value: string) {
  if (!choices[key].includes(value)) return;
  document.documentElement.dataset[key] = value;
  try { localStorage.setItem(prefix + key, value); } catch { /* Apply for this page even without storage. */ }
}
