// Native prompt() is not implemented by every Wails WebView. A dialog also
// keeps keyboard focus and validation in the same document as the caller.
function decision(text: string, value?: string) {
  return new Promise<string | null>((resolve) => {
    const dialog = document.createElement('dialog')
    const form = document.createElement('form')
    form.method = 'dialog'
    const caption = document.createElement('label')
    caption.textContent = text
    caption.style.whiteSpace = 'pre-line'
    const input = document.createElement('input')
    if (value !== undefined) {
      input.value = value
      input.autofocus = true
      caption.appendChild(input)
    }
    const controls = document.createElement('div')
    controls.className = 'row'
    const cancel = document.createElement('button')
    cancel.type = 'button'
    cancel.textContent = '取消'
    const accept = document.createElement('button')
    accept.textContent = '确认'
    accept.className = 'primary'
    accept.value = 'ok'
    controls.append(cancel, accept)
    form.append(caption, controls)
    dialog.appendChild(form)
    document.body.appendChild(dialog)
    cancel.onclick = () => dialog.close()
    dialog.onclose = () => {
      dialog.remove()
      resolve(dialog.returnValue === 'ok' ? input.value : null)
    }
    dialog.showModal()
  })
}
export const promptText = (text: string, value = '') => decision(text, value)
export const confirmAction = async (text: string) => (await decision(text)) !== null
