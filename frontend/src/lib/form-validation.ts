type ValidityFlags = Pick<ValidityState, "valueMissing" | "typeMismatch" | "patternMismatch" | "rangeUnderflow" | "rangeOverflow" | "stepMismatch" | "tooLong" | "tooShort" | "badInput" | "customError">;
export function validationMessage(validity: ValidityFlags, type: string, custom?: string): string {
  if (validity.valueMissing) return "กรอกข้อมูลในช่องนี้";
  if (validity.patternMismatch && custom) return custom;
  if (validity.typeMismatch) return type === "email" ? "กรอกอีเมลให้ถูกต้อง" : type === "url" ? "กรอกลิงก์ให้ถูกต้อง" : "กรอกข้อมูลให้ถูกต้อง";
  if (validity.patternMismatch) return "กรอกข้อมูลให้ตรงรูปแบบที่ระบุ";
  if (validity.rangeUnderflow) return "กรอกค่าไม่น้อยกว่าขั้นต่ำที่กำหนด";
  if (validity.rangeOverflow) return "กรอกค่าไม่เกินค่าสูงสุดที่กำหนด";
  if (validity.stepMismatch) return "กรอกค่าตามช่วงที่กำหนด";
  if (validity.tooLong || validity.tooShort) return "ตรวจสอบความยาวของข้อมูลที่กรอก";
  if (validity.badInput) return "กรอกข้อมูลให้ถูกต้อง";
  return custom || "ตรวจสอบข้อมูลในช่องนี้";
}
type Field = HTMLInputElement | HTMLSelectElement | HTMLTextAreaElement;
export function validateForm(form: HTMLFormElement) {
  const previousNoValidate = form.noValidate;
  const errors = new Map<Field, { node: HTMLSpanElement; previousInvalid: string | null }>();
  let sequence = 0;
  form.noValidate = true;
  function clear(field: Field) {
    const entry = errors.get(field); if (!entry) return;
    const ids = (field.getAttribute("aria-describedby") || "").split(/\s+/).filter(id => id && id !== entry.node.id);
    if (ids.length) field.setAttribute("aria-describedby", ids.join(" ")); else field.removeAttribute("aria-describedby");
    if (entry.previousInvalid === null) field.removeAttribute("aria-invalid"); else field.setAttribute("aria-invalid", entry.previousInvalid);
    entry.node.remove(); errors.delete(field);
  }
  function show(field: Field) {
    let entry = errors.get(field);
    if (!entry) {
      const node = document.createElement("span"); node.className = "field-error validation-error"; node.id = `validation-${crypto.randomUUID?.() ?? `${Date.now()}-${sequence++}`}`; node.setAttribute("role", "alert");
      entry = { node, previousInvalid: field.getAttribute("aria-invalid") }; errors.set(field, entry);
      field.insertAdjacentElement("afterend", node);
    }
    entry.node.textContent = validationMessage(field.validity, field.type, field.dataset.validationMessage);
    const ids = new Set((field.getAttribute("aria-describedby") || "").split(/\s+/).filter(Boolean)); ids.add(entry.node.id); field.setAttribute("aria-describedby", [...ids].join(" ")); field.setAttribute("aria-invalid", "true");
  }
  function submit(event: SubmitEvent) {
    let first: Field | undefined;
    for (const item of Array.from(form.elements)) {
      if (!(item instanceof HTMLInputElement || item instanceof HTMLSelectElement || item instanceof HTMLTextAreaElement) || !item.willValidate) continue;
      if (item.validity.valid) clear(item); else { show(item); first ??= item; }
    }
    if (first) { event.preventDefault(); event.stopImmediatePropagation(); first.focus({ preventScroll: true }); (first.closest("label, .field-label, .control-label") ?? first).scrollIntoView({ block: "center", inline: "nearest", behavior: "auto" }); }
  }
  function update(event: Event) { const field = event.target; if (!(field instanceof HTMLInputElement || field instanceof HTMLSelectElement || field instanceof HTMLTextAreaElement) || !errors.has(field)) return; if (field.validity.valid) clear(field); else show(field); }
  form.addEventListener("submit", submit, true); form.addEventListener("input", update); form.addEventListener("change", update);
  return { destroy() { form.removeEventListener("submit", submit, true); form.removeEventListener("input", update); form.removeEventListener("change", update); for (const field of errors.keys()) clear(field); form.noValidate = previousNoValidate; } };
}
