// A small, hand-drawn network of paths joining the three layers of the repository.
export function RelayArt() {
  return (
    <svg className="art" viewBox="0 0 490 180" fill="none" aria-hidden="true">
      <defs>
        <pattern width="36" height="20" id="mesh" patternUnits="userSpaceOnUse">
          <path
            d="m0 0 36 20M0 20 36 0"
            stroke="#588ffe"
            strokeOpacity=".17"
            strokeWidth=".7"
          />
        </pattern>
        <linearGradient id="top" x2=".8" y2="1">
          <stop stopColor="#87c8ff" />
          <stop offset=".45" stopColor="#4186ff" />
          <stop offset="1" stopColor="#244fdd" />
        </linearGradient>
        <linearGradient id="edge">
          <stop stopColor="#224bba" />
          <stop offset=".5" stopColor="#518ff7" />
          <stop offset="1" stopColor="#112975" />
        </linearGradient>
        <filter id="glow" x="-200%" y="-200%" width="500%" height="500%">
          <feGaussianBlur stdDeviation="5" />
        </filter>
        <path
          id="track"
          d="M-65 2 Q-72 -2 -64 -6 L-8 -36 Q0 -40 8 -36 L64 -6 Q72 -2 65 2 L8 33 Q0 37 -8 33Z"
        />
        <path
          id="side"
          d="M-68 -2 V6 Q-68 9 -63 12 L-8 42 Q0 46 8 42 L63 12 Q68 9 68 6V-2"
        />
      </defs>
      <path fill="url(#mesh)" d="M0 0H490V180H0z" />
      <g stroke="#4277d4" strokeWidth="1.2" strokeLinejoin="round">
        <path d="M0 140 90 90 162 130 270 70 414 150 486 110 558 150M90 10 234 90 72 180M290 83 414 14 486 54 522 34" />
        <path
          d="M144 0 270 70 72 180M306 90 486 -10M198 90 342 170 432 220M450 10 594 90"
          strokeDasharray="4 4"
        />
      </g>
      {[
        [90, 90],
        [162, 130],
        [414, 150],
        [414, 14],
        [162, 50],
        [360, 70],
        [378, 130],
        [486, 54],
        [108, 160],
      ].map(([x, y], i) => (
        <g key={i}>
          <circle cx={x} cy={y} r="8" fill="#3076ff" filter="url(#glow)" />
          <circle cx={x} cy={y} r="3.5" fill="#87c4ff" stroke="#426fff" />
        </g>
      ))}
      {[119, 94, 69].map((y, i) => (
        <g key={y} transform={"translate(291 " + y + ")"}>
          <use
            href="#side"
            fill="url(#edge)"
            stroke="#7caaff"
            strokeOpacity=".65"
          />
          <use
            href="#track"
            fill={i === 2 ? "url(#top)" : "#153579"}
            stroke={i === 2 ? "#b7daff" : "#629dff"}
            strokeWidth="1.3"
          />
          <path
            d="M-51 12 -12 33M25 25 57 8"
            stroke="#a6ccff"
            strokeWidth="1.4"
            opacity=".7"
          />
        </g>
      ))}
      <g
        transform="translate(291 67) scale(1 .55) rotate(45)"
        stroke="white"
        strokeWidth="5"
        strokeLinecap="round"
      >
        <path d="M-13 -13V15M-13 15C-13 -2 13 6 13 -13" />
        {[
          [13, -16],
          [-13, -16],
          [-13, 16],
        ].map(([x, y]) => (
          <circle key={x + "-" + y} cx={x} cy={y} r="6" fill="#4182fd" />
        ))}
      </g>
    </svg>
  );
}
