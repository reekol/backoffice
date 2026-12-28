// Compatibility shim: localization has been removed from the Royal Reels lobby.
// Keep this file available for page shells and cached clients that still request it.
// Do not fetch locale files or reintroduce translated UI strings.
(() => {
  window.currentLanguage = 'en';
  window.t = (_key, fallback = '') => fallback;
  window.loadLanguage = async () => ({});
  window.i18nReady = Promise.resolve({});
})();
