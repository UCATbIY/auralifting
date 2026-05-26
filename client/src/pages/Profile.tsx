import "@styles/globals.scss";
import {
  Button,
  StatsItem,
  StatsGrid,
  UserInfo,
  Card,
} from "@components/index";

function Profile() {
  return (
    <section id="profile-container" className="section">
      <UserInfo name="Даниил" mail="profile@gmail.com" />
      <h2 className="subtitle">Параметры</h2>
      <StatsGrid>
        <StatsItem title="рост" content="182" />
        <StatsItem title="возраст" content="23" />
        <StatsItem title="вес" content="78" />
        <StatsItem title="пол" content="Ⓜ︎" />
      </StatsGrid>
      <h2 className="subtitle">Личные рекорды</h2>
      <Card
        title="Жму 100"
        peculiarity="легендарная"
        description="Пожать штангу 100кг"
      />
      <Card
        title="Старичок зала"
        peculiarity="редкая"
        description="Посетить зал 50 раз"
      />
      <Card
        title="Марафонец"
        peculiarity="эпическая"
        description="Стрик 30 дней"
      />
      <Button textContent="Редактировать профиль" />
    </section>
  );
}

export default Profile;
