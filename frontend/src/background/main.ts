/// <reference types="chrome" />

chrome.runtime.onInstalled.addListener((): void => {
  console.log('Nota installed');
});

chrome.runtime.onMessage.addListener((message: { type: string }, sender: chrome.runtime.MessageSender): boolean => {
  try {
    if (message.type === 'OPEN_SIDEPANEL' && sender.tab?.windowId) {
      chrome.sidePanel.open({ windowId: sender.tab.windowId });
    }
  } catch (error) {
    console.warn('Extension context invalidated, ignoring message:', error);
  }
  return true;
});

// Handle extension context invalidation
chrome.runtime.onSuspend.addListener((): void => {
  console.log('Extension context suspended');
});
