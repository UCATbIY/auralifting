import "./Footer.scss";
import Icon from "@/components/Icon/Icon";

function Footer() {
  return (
    <footer className="footer">
      <nav className="footer__nav">
        <ul className="footer__list">
          <li className="footer__item">
            <button
              className="footer__button footer__button--active"
              data-tab="home"
            >
              <Icon name="home" />
            </button>
          </li>
          <li className="footer__item">
            <button className="footer__button" data-tab="workout">
              <Icon name="workout" />
            </button>
          </li>
          <li className="footer__item">
            <button className="footer__button" data-tab="contacts">
              <Icon name="contacts" />
            </button>
          </li>
          <li className="footer__item">
            <button className="footer__button" data-tab="nutrition">
              <Icon name="nutrition" />
            </button>
          </li>
          <li className="footer__item">
            <button className="footer__button" data-tab="profile">
              <Icon name="profile" />
            </button>
          </li>
        </ul>
        <div className="footer__indicator"></div>
      </nav>
    </footer>
  );
}

export default Footer;
