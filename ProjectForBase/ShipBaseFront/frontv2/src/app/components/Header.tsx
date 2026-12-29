import { Link, useNavigate } from 'react-router-dom';
import { clearSession } from '../store/authSlice';
import { useAppDispatch, useSession } from '../store/hooks';
import { Icon } from './Icon';

export function Header() {
  const dispatch = useAppDispatch();
  const session = useSession();
  const navigate = useNavigate();

  const logout = () => {
    dispatch(clearSession());
    navigate('/');
  };

  return (
    <header className="figmaHeader">
      <Link className="logoLink" to="/">
        <img className="logo" src="/logo.png" alt="СВН" />
      </Link>
      <nav>
        <a href="/#about">О приложении</a>
        <a href="/#contacts">Контакты</a>
        {session && (
          <button type="button" className="roundIcon" aria-label="Выйти" onClick={logout}>
            <Icon name="logout" />
          </button>
        )}
      </nav>
    </header>
  );
}
