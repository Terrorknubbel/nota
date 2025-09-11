interface WindowWithNota extends Window {
  __notaInjected?: boolean;
}

if (!(window as WindowWithNota).__notaInjected) {
  (window as WindowWithNota).__notaInjected = true;

  const btn: HTMLButtonElement = document.createElement('button');
  btn.textContent = 'Nota';
  btn.style.position = 'fixed';
  btn.style.top = '50%';
  btn.style.right = '8px';
  btn.style.transform = 'translateY(-50%)';
  btn.style.zIndex = '2147483647';
  btn.style.padding = '8px 10px';
  btn.style.borderRadius = '8px';

  btn.addEventListener('click', (): void => {
    chrome.runtime.sendMessage({ type: 'OPEN_SIDEPANEL' });
  });

  document.documentElement.appendChild(btn);
}
