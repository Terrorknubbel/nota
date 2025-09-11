/// <reference types="chrome" />

chrome.runtime.onInstalled.addListener((): void => {
  console.log('Nota installed');
});
