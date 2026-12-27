// SPDX-License-Identifier: MIT

const CONTAINER = 'GTM-TNFVD8R9';
const KEY = 'octane-analytics-consent';
const VALID_FOR = 365 * 24 * 60 * 60 * 1000;

export type Choice = 'granted' | 'denied';

declare global {
  interface Window {
    dataLayer?: unknown[];
  }
}

let loaded = false;

/** The choice that the visitor made in the last 12 months, if any. */
export function savedChoice(): Choice | undefined {
  try {
    const {choice, time} = JSON.parse(localStorage.getItem(KEY) ?? '{}');
    const valid = Date.now() - time < VALID_FOR;
    return valid && (choice === 'granted' || choice === 'denied') ? choice : undefined;
  } catch {
    return undefined;
  }
}

/** Keeps the choice, and starts or stops the measurement. */
export function choose(choice: Choice): void {
  try {
    localStorage.setItem(KEY, JSON.stringify({choice, time: Date.now()}));
  } catch {
    // Without storage the choice holds for this page load.
  }
  if (choice === 'granted') {
    loadTagManager();
  } else if (loaded) {
    gtag('consent', 'update', {analytics_storage: 'denied'});
    deleteAnalyticsCookies();
    // Only a new page load removes the scripts that run already.
    window.location.reload();
  }
}

/** Loads the container once. Call it only after the visitor accepted. */
export function loadTagManager(): void {
  if (loaded) {
    return;
  }
  loaded = true;
  gtag('consent', 'default', {
    ad_storage: 'denied',
    ad_user_data: 'denied',
    ad_personalization: 'denied',
    analytics_storage: 'denied',
  });
  gtag('consent', 'update', {analytics_storage: 'granted'});
  // The development server does not send visits.
  if (process.env.NODE_ENV !== 'production') {
    return;
  }
  window.dataLayer!.push({'gtm.start': Date.now(), event: 'gtm.js'});
  const script = document.createElement('script');
  script.async = true;
  script.src = `https://www.googletagmanager.com/gtm.js?id=${CONTAINER}`;
  document.head.append(script);
}

/** Sends an event to Tag Manager, if the visitor accepted. */
export function track(event: string, parameters: Record<string, string>): void {
  if (loaded) {
    window.dataLayer!.push({event, ...parameters});
  }
}

// Tag Manager reads a consent command only as an `arguments` object, not as an array.
function gtag(..._command: unknown[]): void {
  window.dataLayer ??= [];
  window.dataLayer.push(arguments);
}

function deleteAnalyticsCookies(): void {
  for (const cookie of document.cookie.split('; ')) {
    const name = cookie.split('=')[0];
    if (name.startsWith('_ga')) {
      const expired = `${name}=; Max-Age=0; path=/`;
      document.cookie = expired;
      document.cookie = `${expired}; domain=${window.location.hostname}`;
    }
  }
}
