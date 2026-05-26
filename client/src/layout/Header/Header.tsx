import "./Header.scss";
import Icon from "@/components/Icon/Icon";
import currencyIcon from "@/assets/icons/currency.svg";
function Header() {
  return (
    <header className="header">
      <Icon name="community" />
      <span className="header-page" id="sectionName"></span>
      <div className="header-balance">
        <img src={currencyIcon} alt="Currency" className="header-currency" />
        <span className="header-quantity">0.00</span>
      </div>
      <Icon name="shop" />
    </header>
  );
}

export default Header;
