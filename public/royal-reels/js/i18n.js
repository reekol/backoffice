// Compatibility shim: localization has been removed from the Royal Reels lobby.
// Older cached page shells may still request this script. Do not fetch locale files.
(() => {
  window.currentLanguage = 'en';
  window.t = (_key, fallback = '') => fallback;
  window.loadLanguage = async () => ({});
  window.i18nReady = Promise.resolve({});
})();
