// SPDX-License-Identifier: MIT

import {useEffect, useState, type ReactNode} from 'react';
import Link from '@docusaurus/Link';
import {choose, loadTagManager, savedChoice, type Choice} from '../analytics/consent';
import styles from './Root.module.css';

/** Asks once if the site may measure the visit. The footer opens the question again. */
export default function Root({children}: {children: ReactNode}): ReactNode {
  const [asking, setAsking] = useState(false);

  useEffect(() => {
    const choice = savedChoice();
    if (choice === 'granted') {
      loadTagManager();
    }
    setAsking(choice === undefined);

    const reopen = ({target}: MouseEvent) => {
      if (target instanceof Element && target.closest('[data-cookie-settings]')) {
        setAsking(true);
      }
    };
    document.addEventListener('click', reopen);
    return () => document.removeEventListener('click', reopen);
  }, []);

  const answer = (choice: Choice) => {
    setAsking(false);
    choose(choice);
  };

  return (
    <>
      {children}
      {asking && (
        <section className={styles.banner} aria-label="Cookies">
          <p>
            May we use Google Analytics cookies to learn which pages people read and what they
            do on them? The site works the same if you refuse. <Link to="/privacy">Privacy</Link>
          </p>
          <div className={styles.buttons}>
            <button type="button" onClick={() => answer('denied')}>
              Refuse
            </button>
            <button type="button" onClick={() => answer('granted')}>
              Accept
            </button>
          </div>
        </section>
      )}
    </>
  );
}
