import { Link } from 'react-router-dom';
import { Header } from '../components/Header';
import { Icon } from '../components/Icon';
import { useSession } from '../store/hooks';

function FigmaFeature({ img, label }: { img: string; label: string }) {
  return (
    <div className="figmaFeature">
      <img src={img} alt="" />
      <span>{label}</span>
    </div>
  );
}

function FooterItem({ img, text }: { img: string; text: string }) {
  return (
    <div className="footerItem">
      <img src={img} alt="" />
      <span>{text}</span>
    </div>
  );
}

export function LandingPage() {
  const session = useSession();
  const cabinetPath = session
    ? (session.role ?? 'client') === 'admin'
      ? '/admin'
      : '/client'
    : '/login';

  return (
    <main className="landingPage">
      <section className="landingHero">
        <img className="bg" src="/9da6100bec56274648cdc30cf7c6bd511dae721e.png" alt="" />
        <Header />
        <div className="landingTitle">
          <h1>ЦЕНТР ОТДЫХА<br />НА ВОЛГЕ<br />ЯХТ КЛУБ "СВН"</h1>
        </div>
        <div className="speedPanel">
          <FigmaFeature img="/fd4f2d38107a4a0660c687226bcffbd09bf595dd.png" label="БЫСТРЕЕ" />
          <FigmaFeature img="/8365b697a02bf8b9cb2e3e8e2e76a95e108a0192.png" label="УДОБНЕЕ" />
          <FigmaFeature img="/cbc102b0d7528d414821301b08d27761ac375cb8.png" label="ЛУЧШЕ" />
          <Link to={cabinetPath} className="orangeBlock">
            {session ? 'ПРОФИЛЬ' : 'ВОЙТИ В АККАУНТ'}
          </Link>
          <div className="speedNotice">
            <Icon name="bell" />
            Уведомления приходят, когда ваша лодка становится следующей на спуск или подъем.
          </div>
        </div>
        <img className="forestLine" src="/forest.svg" alt="" />
      </section>

      <section id="about" className="landingAbout">
        <div className="phoneShot">
          <img src="/83fabc1234378567ecfd1252747c1450632c4f00.png" alt="Экран приложения" />
        </div>
        <article>
          <h2>КРАТКАЯ<br />ИНФОРМАЦИЯ</h2>
          <p>
            ShipBase управляет очередью спуска и подъема катеров. Пользователь выбирает
            действие, видит свое место, а администратор обрабатывает заявки по трем столбцам.
          </p>
          <p>
            Для спуска заполняется форма с временем, датой и районом плавания. Для подъема
            заявка создается сразу, без дополнительных полей.
          </p>
          <Link className="aboutButton" to={cabinetPath}>
            {session ? 'ПРОФИЛЬ' : 'ВОЙТИ'}
          </Link>
        </article>
      </section>

      <footer id="contacts" className="figmaFooter">
        <FooterItem img="/a7a6cf688d8f1143de180e7772759ee827b4097a.png" text="@SHP_BASE64" />
        <FooterItem img="/6a5603f63849baaff6f6f711907a1ab31c7fa498.png" text="@SHP_BASE64" />
        <FooterItem img="/6d88d25547e81cf72ecfe09039c8eae31d05df25.png" text="+7 927 123 1234" />
        <FooterItem img="/8d36d69c09fbf16cda406c21c8ea393e050734b2.png" text="КУЗБАССКАЯ УЛИЦА, САРАТОВ" />
      </footer>
    </main>
  );
}
