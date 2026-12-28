// SPDX-License-Identifier: MIT

import type {ReactNode} from 'react';
import Link from '@docusaurus/Link';
import useBaseUrl from '@docusaurus/useBaseUrl';
import Layout from '@theme/Layout';
import {OperationTable} from '../components/Adapter';
import {GetStories, Install} from '../components/Install';
import {CredentialsNeedNewerRelease} from '../components/NewOptions';
import {storyFiles, versions} from '../components/data';
import styles from './index.module.css';

const REPO = 'https://github.com/evcorehq/octane';

function Window({title, children}: {title: string; children: ReactNode}): ReactNode {
  return (
    <div className={styles.window}>
      <div className={styles.windowBar} aria-hidden="true">
        <span className={`${styles.dot} ${styles.dotR}`} />
        <span className={`${styles.dot} ${styles.dotY}`} />
        <span className={`${styles.dot} ${styles.dotG}`} />
        <span className={styles.windowTitle}>{title}</span>
      </div>
      {children}
    </div>
  );
}

function Section({
  kicker,
  title,
  lede,
  alt = false,
  children,
}: {
  kicker: string;
  title: string;
  lede: ReactNode;
  alt?: boolean;
  children: ReactNode;
}): ReactNode {
  return (
    <section className={`${styles.section} ${alt ? styles.sectionAlt : ''}`}>
      <div className={styles.sectionInner}>
        <p className={styles.kicker}>{kicker}</p>
        <h2 className={styles.sectionTitle}>{title}</h2>
        <p className={styles.sectionLede}>{lede}</p>
        {children}
      </div>
    </section>
  );
}

function Hero(): ReactNode {
  return (
    <header className={styles.hero}>
      <div className={styles.heroGrid} />
      <div className={styles.heroInner}>
        <span className={styles.eyebrow}>OCPP 1.6J · 2.0.1 · 2.1</span>
        <h1 className={styles.title}>
          Test your CSMS against OCPP, <span className={styles.titleAccent}>message by message.</span>
        </h1>
        <p className={styles.subtitle}>
          OCTANE is an open-source tool that plays the charging stations, talks to your
          CSMS over OCPP-J, and checks each answer against the specification. You change
          nothing in your CSMS.
        </p>
        <div className={styles.ctaRow}>
          <Link className={styles.btnPrimary} to="/docs/test-your-csms">
            Test your CSMS
          </Link>
          <Link className={styles.btnGhost} to="/docs/test-your-csms/build-an-adapter">
            Build an adapter for your CSMS
          </Link>
          <Link className={styles.btnGhost} to={REPO}>
            Source on GitHub
          </Link>
        </div>
        <p className={styles.installLine}>
          <span>
            Packages for Linux, macOS and Windows. <Link to="/docs/installation">Install</Link>
          </span>
        </p>
        <div className={styles.heroShot}>
          <Window title="octane tui scenarios/v16">
            <img
              src={useBaseUrl('/img/tui/run.png')}
              alt="The terminal interface of OCTANE during a run. On the left, the result of each story. On the right, the steps of one story and the OCPP messages that the station and the CSMS sent."
              width={2266}
              height={1256}
            />
          </Window>
          <p className={styles.caption}>
            <code>octane tui</code>: choose the stories, run them, and read every message
            while it is sent. <Link to="/docs/operations/tui">See the terminal interface</Link>
          </p>
        </div>
      </div>
    </header>
  );
}

// From a run of scenarios/v16 against the engine at github.com/evcorehq/ocpp.
const RUN = `$ octane run scenarios/v16 --connection my-csms --progress text
[1/82] passed  authorize_idtag_blocked  1.37s
[2/82] passed  authorize_idtag_expired  1.32s
[3/82] passed  authorize_idtag_invalid  1.33s
[4/82] passed  certificate_renew_accepted  6.58s
[5/82] passed  certificate_renew_rejected  3.45s
[6/82] passed  connector_lock_faulted  1.82s
[7/82] passed  connector_unlock_notsupported  3.43s
[8/82] passed  datatransfer_vendor_unknown  1.34s
…
[82/82] passed  trigger_message_rejected  3.44s
passed=82 failed=0 skipped=0 cache-hits=0
report-dir=reports/18f4e0a0263842e8`;

const ACTION = `- uses: evcorehq/octane/action@v0
  with:
    csms-endpoint: ws://172.17.0.1:9000
    control-endpoint: http://172.17.0.1:8100
    stories: scenarios/v16`;

const ADAPTER_STEPS = [
  {
    title: 'Map your API',
    text: 'Find the call that registers a station, the one that sends a command, and the one that stores an id token.',
  },
  {
    title: 'Write the adapter',
    text: 'A small HTTP server that makes those calls. The guide has a complete example in Python, Go, TypeScript, Java, C# and Rust, and a prompt for a coding agent.',
  },
  {
    title: 'Let OCTANE check it',
    text: 'octane adapter check sends every operation, and says what works, what is not supported and what is wrong.',
  },
  {
    title: 'Run the stories',
    text: 'Start with three, then run them all, on your machine and on each pull request.',
  },
];

function YourCsms(): ReactNode {
  return (
    <Section
      kicker="For CSMS developers"
      title="Test your own CSMS"
      lede={
        <>
          In many stories your CSMS has to act first: send a <code>Reset</code>, or block an
          id token. An adapter asks it to, through the API that you have already. Three
          operations reach almost every story.
        </>
      }
    >
      <div className={styles.adapter}>
        <ol className={styles.adapterSteps}>
          {ADAPTER_STEPS.map(({title, text}) => (
            <li key={title}>
              <h3 className={styles.cardTitle}>{title}</h3>
              <p>{text}</p>
            </li>
          ))}
        </ol>
        <div className={styles.adapterTable}>
          <h3 className={styles.cardTitle}>Stories that you can run</h3>
          <OperationTable first={4} />
          <Link className={styles.btnPrimary} to="/docs/test-your-csms/build-an-adapter">
            Build your adapter, step by step
          </Link>
        </div>
      </div>
    </Section>
  );
}

const PROFILES = [
  {wants: 'No credentials', set: 'nothing: this is the default'},
  {wants: 'A password', set: '--security-profile 1'},
  {wants: 'A password, over TLS', set: '--security-profile 2'},
  {wants: 'A client certificate', set: '--security-profile 3'},
];

const SIGN_IN = `$ export OCTANE_STATION_PASSWORD='…'
$ octane run scenarios/v16 \\
    --csms-endpoint wss://csms.example.org/ocpp \\
    --security-profile 2 \\
    --station-id EVSE-0042`;

function SignIn(): ReactNode {
  return (
    <Section
      kicker="Security profiles"
      title="Sign in the way your CSMS wants"
      lede="OCTANE signs in as your charging stations do, with the security profiles of OCPP, and runs every story."
      alt
    >
      <div className={styles.columns}>
        <table className={styles.profiles}>
          <thead>
            <tr>
              <th>Your CSMS wants</th>
              <th>Set</th>
            </tr>
          </thead>
          <tbody>
            {PROFILES.map(({wants, set}) => (
              <tr key={wants}>
                <td>{wants}</td>
                <td>{set.startsWith('--') ? <code>{set}</code> : set}</td>
              </tr>
            ))}
          </tbody>
        </table>
        <div>
          <Window title="A password, over TLS">
            <pre className={styles.code}>{SIGN_IN}</pre>
          </Window>
          <p className={styles.note}>
            The checks stay as strict as before, and no report shows the password.{' '}
            <Link to="/docs/station-credentials">Find your case</Link>
          </p>
        </div>
      </div>
      <div className={styles.release}>
        <CredentialsNeedNewerRelease />
      </div>
    </Section>
  );
}

function TwoWays(): ReactNode {
  return (
    <Section
      kicker="On screen or in CI"
      title="The same run, with or without a person"
      lede="The full screen is for you. The command is for scripts, CI jobs and coding agents. Both run the same stories and write the same reports."
    >
      <div className={styles.columns}>
        <Window title="The command">
          <pre className={styles.code}>{RUN}</pre>
        </Window>
        <div>
          <Window title="The GitHub Action">
            <pre className={styles.code}>{ACTION}</pre>
          </Window>
          <p className={styles.note}>
            A failed story fails the job, and each failed step names the requirement of the
            specification behind it. GitHub Actions, GitLab and Jenkins show the results from{' '}
            <code>junit.xml</code>. There are also JSON, HTML, Markdown, CSV and Robot
            Framework reports. <Link to="/docs/operations/ci-integration">Set up CI</Link>
          </p>
        </div>
      </div>
    </Section>
  );
}

const IS = [
  'A set of charging stations that follow the specification, for your CSMS to talk to.',
  'A check of each answer, with the section of OCPP that it comes from.',
  'The same stories for every CSMS, with no list of exceptions.',
];

const IS_NOT = [
  'A certification. Only the Open Charge Alliance certifies OCPP products.',
  'A test for charging stations. It tests the other side.',
  'A CSMS. You bring yours.',
  'A look inside your CSMS. It sees the messages, not the database or the invoices.',
];

function IsAndIsNot(): ReactNode {
  return (
    <Section
      kicker="What to expect"
      title="What OCTANE is, and what it is not"
      lede="A tool that says whether something is right must be clear about what it checks."
      alt
    >
      <div className={styles.columns}>
        <div>
          <h3 className={styles.listTitle}>It is</h3>
          <ul className={`${styles.list} ${styles.listYes}`}>
            {IS.map((text) => (
              <li key={text}>{text}</li>
            ))}
          </ul>
        </div>
        <div>
          <h3 className={styles.listTitle}>It is not</h3>
          <ul className={`${styles.list} ${styles.listNo}`}>
            {IS_NOT.map((text) => (
              <li key={text}>{text}</li>
            ))}
          </ul>
          <Link to="/docs/concepts/what-octane-is-not">The full list, with reasons</Link>
        </div>
      </div>
    </Section>
  );
}

function ForWhom(): ReactNode {
  return (
    <Section
      kicker="Who uses it"
      title="For the people who build a CSMS, and those who choose one"
      lede="You need the address of a CSMS that you may test, and a terminal."
    >
      <div className={styles.columns}>
        <div className={styles.card}>
          <h3 className={styles.cardTitle}>You develop a CSMS</h3>
          <p>
            Find the message that breaks the specification before a charging station does.
            Run the stories on each pull request, and compare two runs to see what a
            change did on the wire.
          </p>
          <Link to="/docs/test-your-csms">Test your CSMS</Link>
        </div>
        <div className={styles.card}>
          <h3 className={styles.cardTitle}>You operate charging stations</h3>
          <p>
            Run the same stories against each CSMS on your list, and read the reports
            next to each other. There are adapters for CitrineOS, Codetics OCPP, EVtivity
            and SteVe.
          </p>
          <Link to="/docs/test-your-csms/ready-adapters">See the adapters</Link>
        </div>
      </div>
    </Section>
  );
}

const STORY = `Given the CSMS is reachable
And   the operator has provisioned id token
      "{blocked_idTag}" with status "Blocked"

When  station "CP01" sends Authorize
      with idTag "{blocked_idTag}"
Then  the CSMS responds to Authorize
      with idTagInfo.status "Blocked"
      within 30 seconds`;

const MESSAGES = `> [2, "octane-authorize-2", "Authorize",
   {"idTag": "BLOCKED01"}]

< [3, "octane-authorize-2",
   {"idTagInfo": {"status": "Blocked"}}]`;

const VERDICT = `passed  authorize_idtag_blocked

OCPP-J 1.6
§4.1  Authorize
§7.2  AuthorizationStatus`;

const STEPS = [
  {title: 'A story says what must happen', code: STORY, note: 'A text file in the repository. You can read it without knowing Go.'},
  {title: 'OCTANE sends real messages', code: MESSAGES, note: 'Over a WebSocket, as a charging station does.'},
  {title: 'The answer passes or fails', code: VERDICT, note: 'Each result names the section of the specification that the story checks.'},
];

function HowItWorks(): ReactNode {
  return (
    <Section
      kicker="How it works"
      title="From a sentence to a verdict"
      lede="This story presents an id token that the CSMS has blocked."
      alt
    >
      <ol className={styles.steps}>
        {STEPS.map(({title, code, note}) => (
          <li key={title}>
            <h3 className={styles.cardTitle}>{title}</h3>
            <pre className={`${styles.code} ${styles.stepCode}`}>{code}</pre>
            <p className={styles.note}>{note}</p>
          </li>
        ))}
      </ol>
    </Section>
  );
}

function Coverage(): ReactNode {
  return (
    <Section
      kicker="Coverage"
      title={`${storyFiles} stories for three OCPP versions`}
      lede="A story that fits OCPP 2.0.1 and 2.1 runs in both. The numbers come from the repository each time this site is built."
    >
      <div className={styles.versions}>
        {versions.map(({version, stories, areas}) => (
          <div className={styles.card} key={version}>
            <h3 className={styles.cardTitle}>OCPP {version}</h3>
            <p className={styles.count}>
              <strong>{stories.length}</strong> stories
            </p>
            <ul className={styles.areas}>
              {areas.map(({name, stories: count}) => (
                <li key={name}>
                  <span>{name}</span>
                  <span>{count}</span>
                </li>
              ))}
            </ul>
          </div>
        ))}
      </div>
      <p className={styles.note}>
        <Link to="/docs/reference/ocpp-coverage">Every story, with its section of the specification</Link>
      </p>
    </Section>
  );
}

const GRADES = [
  {grade: 'A', score: '900 or more, and every essential story passed'},
  {grade: 'B', score: '750 or more'},
  {grade: 'C', score: '600 or more'},
  {grade: 'D', score: '400 or more'},
  {grade: 'E', score: 'less than 400'},
];

function Score(): ReactNode {
  return (
    <Section
      kicker="The score"
      title="One number, from 0 to 1000"
      lede={
        <>
          <code>octane score</code> rates a CSMS from its reports, for each OCPP version.
          Every area counts, so many passed stories in one area cannot hide another that
          does not work.
        </>
      }
      alt
    >
      <div className={styles.columns}>
        <table className={styles.grades}>
          <thead>
            <tr>
              <th>Grade</th>
              <th>Score</th>
            </tr>
          </thead>
          <tbody>
            {GRADES.map(({grade, score}) => (
              <tr key={grade}>
                <td>{grade}</td>
                <td>{score}</td>
              </tr>
            ))}
          </tbody>
        </table>
        <div>
          <p>
            The same reports always give the same score. The output also says how much the
            score moves when the weights change, and which stories hold it down.
          </p>
          <p>
            It is a measure for your own work, not a certificate.{' '}
            <Link to="/docs/operations/score">How the score is calculated</Link>
          </p>
        </div>
      </div>
    </Section>
  );
}

const TRY = 'octane tui scenarios --ocpp-version all --csms-endpoint ws://localhost:9000';

function TryIt(): ReactNode {
  return (
    <section className={styles.ctaBand}>
      <div className={styles.sectionInner}>
        <h2 className={styles.ctaTitle}>Try it now</h2>
        <p className={styles.ctaText}>
          Install the package, then run the stories against your CSMS.
        </p>
        <div className={styles.tryCode}>
          <Install />
          <GetStories then={TRY} />
        </div>
        <p className={styles.ctaText}>
          Replace <code>ws://localhost:9000</code> with the address of your CSMS, without
          the station id. <Link to="/docs/set-the-urls">Set the URLs of your CSMS</Link>
        </p>
        <div className={styles.ctaRow}>
          <Link className={styles.btnPrimary} to="/docs/getting-started">
            Get started
          </Link>
          <Link className={styles.btnGhost} to={`${REPO}/blob/main/CONTRIBUTING.md`}>
            Contribute a story
          </Link>
          <Link className={styles.btnGhost} to="/docs/faq">
            Questions and answers
          </Link>
        </div>
      </div>
    </section>
  );
}

export default function Home(): ReactNode {
  return (
    <Layout
      title="Test your CSMS against OCPP 1.6J, 2.0.1 and 2.1"
      description="OCTANE is an open-source tool that plays the charging stations, talks to your CSMS over OCPP-J, and checks each answer against the specification."
    >
      <div className={styles.page}>
        <Hero />
        <main>
          <YourCsms />
          <SignIn />
          <TwoWays />
          <IsAndIsNot />
          <ForWhom />
          <HowItWorks />
          <Coverage />
          <Score />
          <TryIt />
        </main>
      </div>
    </Layout>
  );
}
