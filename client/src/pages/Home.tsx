import "@styles/globals.scss";
import { StatsGrid, StatsItem, Card, ActivityGrid } from "@components/index";

function Home() {
  return (
    <section id="home-container" className="section">
      <h1 className="title">Добро пожаловать</h1>
      <h2 className="subtitle">Ваш фитнес-помощник</h2>
      <StatsGrid>
        <StatsItem title="стрик" content="5" />
        <StatsItem title="тренеровки" content="23" />
        <StatsItem title="программа" content="н" />
        <StatsItem title="прогресс" content="17%" />
      </StatsGrid>
      <ActivityGrid
        title="Активность за неделю"
        activity={[true, false, false, true, false, true, false]}
      />
      <Card
        title="Рекомендации"
        peculiarity=""
        description="Хорошо питайся, почаще улыбайся, фокусируйся на качестве, а не на объеме"
      />
      <Card
        title="Мотивация дня"
        peculiarity=""
        description="Чемпионы не рождаются в спортзалах. Их делают из того, что скрыто глубоко внутри. - Мухаммед Али"
      />
    </section>
  );
}

export default Home;
