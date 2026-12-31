const eye = (
  <>
    <path d="M2 12S6 5 12 5s10 7 10 7-4 7-10 7S2 12 2 12Z" />
    <circle cx="12" cy="12" r="3" />
  </>
);

const icons = {
  mail: (
    <>
      <rect x="2" y="4.5" width="20" height="15" rx="3" />
      <path d="m3 6 9 7 9-7" />
    </>
  ),
  lock: (
    <>
      <rect x="4" y="10" width="16" height="11" rx="2.5" />
      <path d="M7.5 10V7a4.5 4.5 0 1 1 9 0v3M12 15v2" />
    </>
  ),
  arrow: <path d="M4 12h16m-6-6 6 6-6 6" />,
  previous: <path d="m15 6-6 6 6 6" />,
  calendar: (
    <>
      <rect x="3.5" y="5" width="17" height="16" rx="2.5" />
      <path d="M7.5 3v4m9-4v4m-13 3h17" />
    </>
  ),
  show: eye,
  hide: (
    <>
      {eye}
      <path d="M3 3l18 18" />
    </>
  ),
  user: (
    <>
      <circle cx="12" cy="8" r="4" />
      <path d="M4 21a8 8 0 0 1 16 0" />
    </>
  ),
  experience: (
    <>
      <rect x="2" y="7" width="20" height="14" rx="3" />
      <path d="M8 7V4q0-1 2-1h4q2 0 2 1v3M2 12q10 4 20 0M12 13v3" />
    </>
  ),
  education: <path d="m2 9 10-5 10 5-10 5-10-5Zm4 2v6q6 5 12 0v-6m4-2v7" />,
  projects: (
    <path d="M2 7q0-3 3-3h4l3 3h7q3 0 3 3v7q0 3-3 3H5q-3 0-3-3ZM2 10h20" />
  ),
  links: (
    <path d="m9 15 6-6m-6 1-4 4a4 4 0 0 0 6 6l4-4m0-2 4-4a4 4 0 0 0-6-6L9 8" />
  ),
  share: (
    <path d="M15 4h5v5m0-5L10 14m1-9H6q-3 0-3 3v10q0 3 3 3h10q3 0 3-3v-5" />
  ),
  upload: <path d="M12 16V3m-5 5 5-5 5 5M3 15v3q0 3 3 3h12q3 0 3-3v-3" />,
  file: <path d="M5 2h9l5 5v15H5ZM14 2v6h5M9 12h6m-6 4h6" />,
  check: <path d="m4 12 5 5L20 6" />,
};

export function Icon({ name }: { name: keyof typeof icons }) {
  return (
    <svg
      className="shrink-0"
      width="20"
      height="20"
      viewBox="0 0 24 24"
      fill="none"
      stroke="currentColor"
      strokeWidth="1.7"
      strokeLinecap="round"
      strokeLinejoin="round"
      aria-hidden="true"
    >
      {icons[name]}
    </svg>
  );
}
