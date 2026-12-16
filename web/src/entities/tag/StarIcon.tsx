// Звезда избранного (Figma, «Звезда избранного»): контур — muted,
// заливка — accent-text. Цвет задаёт родитель через currentColor.
export function StarIcon({
  filled,
  size = 16,
}: {
  filled: boolean
  size?: number
}) {
  return (
    <svg
      className={`star-icon ${filled ? 'star-icon--filled' : ''}`}
      viewBox="0 0 20 20"
      width={size}
      height={size}
      aria-hidden="true"
    >
      <path
        d="M10 2.2998L12.175 7.8068L18.084 8.1728L13.519 11.9428L14.996 17.6768L10 14.4998L5.00402 17.6768L6.48102 11.9428L1.91602 8.1728L7.82502 7.8068L10 2.2998Z"
        fill={filled ? 'currentColor' : 'none'}
        stroke="currentColor"
        strokeWidth="1.5"
        strokeLinejoin="round"
      />
    </svg>
  )
}
