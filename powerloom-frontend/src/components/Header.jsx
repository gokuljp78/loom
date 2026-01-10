export default function Header({ onMenuClick }) {
  return (
    <header className="header">
      <span className="logo">PowerLoom</span>
      <button className="menu-btn" onClick={onMenuClick}>
        &#8942;
      </button>
    </header>
  );
}
