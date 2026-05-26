import "@styles/globals.scss";
import { Input, Button, StatsItem, StatsGrid } from "@components/index";

function Nutrition() {
  return (
    <section id="nutrition-container" className="section">
      <h1 className="title">Отслеживай свой рацион</h1>
      <h2 className="subtitle">Улучшай свое питание</h2>
      <StatsGrid>
        <StatsItem title="калории" content="0 / 0" />
        <StatsItem title="белки" content="0 / 0" />
        <StatsItem title="жиры" content="0 / 0" />
        <StatsItem title="углеводы" content="0 / 0" />
      </StatsGrid>
      <h2 className="subtitle">Добавить прием пищи</h2>
      <Input placeholder="калории" type="number" />
      <Input placeholder="белки (г)" type="number" />
      <Input placeholder="жиры (г)" type="number" />
      <Input placeholder="углеводы (г)" type="number" />
      <Button textContent="Загрузить данные" />
    </section>
  );
}

export default Nutrition;
