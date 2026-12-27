// SPDX-License-Identifier: MIT

// The events that Google Analytics does not see by itself. ADR 0013 lists them.

import type {ClientModule} from '@docusaurus/types';
import {track} from './consent';

const MAX_TEXT = 100;
const TYPING_PAUSE = 1500;
const READING_TIME = 1000;

let sections: IntersectionObserver | undefined;

function onClick({target}: MouseEvent): void {
  if (!(target instanceof Element)) {
    return;
  }
  const tab = target.closest('[role="tab"]');
  if (tab) {
    track('select_tab', {tab_label: tab.textContent ?? ''});
    return;
  }
  const block = target.closest('button')?.closest('.theme-code-block');
  if (block && target.closest('[class*="copyButton"]')) {
    const language = /language-(\S+)/.exec(block.className)?.[1] ?? '';
    const line = block.querySelector('.token-line')?.textContent ?? '';
    track('copy_code', {code_language: language, code_text: line.trim().slice(0, MAX_TEXT)});
  }
}

let typing: number | undefined;

function onInput({target}: Event): void {
  if (!(target instanceof HTMLInputElement) || !target.matches('.navbar__search-input')) {
    return;
  }
  window.clearTimeout(typing);
  const term = target.value.trim().slice(0, MAX_TEXT);
  if (term) {
    typing = window.setTimeout(() => track('search', {search_term: term}), TYPING_PAUSE);
  }
}

function onVideo(event: Event): void {
  if (event.target instanceof HTMLVideoElement) {
    track(event.type === 'play' ? 'video_start' : 'video_complete', {
      video_title: event.target.getAttribute('aria-label') ?? event.target.currentSrc,
    });
  }
}

/** Sends `read_section` for each heading that stays on the screen. */
function watchSections(): void {
  sections?.disconnect();
  const timers = new Map<Element, number>();
  const observer = new IntersectionObserver((entries) => {
    for (const {target, isIntersecting} of entries) {
      window.clearTimeout(timers.get(target));
      if (isIntersecting) {
        const send = () => {
          observer.unobserve(target);
          track('read_section', {section_id: target.id || (target.textContent ?? '')});
        };
        timers.set(target, window.setTimeout(send, READING_TIME));
      }
    }
  });
  document.querySelectorAll('main h2').forEach((heading) => observer.observe(heading));
  sections = observer;
}

if (typeof document !== 'undefined') {
  document.addEventListener('click', onClick);
  document.addEventListener('input', onInput);
  // Media events do not bubble.
  document.addEventListener('play', onVideo, true);
  document.addEventListener('ended', onVideo, true);
}

const events: ClientModule = {
  onRouteDidUpdate({location, previousLocation}) {
    if (location.pathname !== previousLocation?.pathname) {
      watchSections();
    }
  },
};

export default events;
