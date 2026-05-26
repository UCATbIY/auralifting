import "@styles/globals.scss";
import { Card, Button } from "@/components/index";

function Workout() {
  const workouts = [
    {
      id: 1,
      title: "Фуллбади",
      peculiarity: "3 раза в неделю",
      description: "Основная база. Подойдёт новичкам прогрессировать",
    },
    {
      id: 2,
      title: "Сплит",
      peculiarity: "4 раза в неделю",
      description:
        "Разделение мышечных групп по дням. Подойдёт спортсменам с опытом",
    },
    {
      id: 3,
      title: "Верх-низ",
      peculiarity: "4 раза в неделю",
      description:
        "Тело делится на два основных модуля. Легко прогрессировать. Подойдёт всем",
    },
    {
      id: 4,
      title: "Гибрид",
      peculiarity: "гибкий график",
      description:
        "Гибридная программа тренировок, смешанная с другими тренировками. Подойдет опытным",
    },
  ];

  return (
    <section id="workout-container" className="section">
      <h1 className="title">Программа на сегодня</h1>
      <h2 className="subtitle">Выберите чем заняться</h2>
      {workouts.map((workouts) => (
        <Card
          key={workouts.id}
          title={workouts.title}
          peculiarity={workouts.peculiarity}
          description={workouts.description}
        />
      ))}
      <Button textContent="Создать свою тренеровку" />
    </section>
  );
}

export default Workout;
