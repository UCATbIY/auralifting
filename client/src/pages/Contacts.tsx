import "@styles/globals.scss";
import { Card, Input } from "@/components/index";

function Contacts() {
  const contacts = [
    {
      id: 1,
      title: "Иван Иванов",
      peculiarity: "в зале",
      description: "Привет, ты сегодня приедешь?",
    },
    {
      id: 2,
      title: "Михаил Смирнов",
      peculiarity: "",
      description: "Я про этот протеин говорил. Вот, оцени мой прогресс",
    },
    {
      id: 3,
      title: "Андрей Кузнецов",
      peculiarity: "в зале",
      description: "Сегодня вообще людей мало, приходи",
    },
    {
      id: 4,
      title: "Алексей Попов",
      peculiarity: "",
      description: "Через 15 минут буду, сейчас дела доделаю",
    },
    {
      id: 5,
      title: "Алексей Васильев",
      peculiarity: "",
      description: "Нашел программу тренеровок, чекни",
    },
  ];
  return (
    <section id="contacts-container" className="section">
      <h1 className="title">Друзья с вашего зала</h1>
      <h2 className="subtitle">Предложите встретится</h2>
      <Input placeholder="Поиск по фитнес-клубу или имени" type="text" />
      {contacts.map((contacts) => (
        <Card
          key={contacts.id}
          title={contacts.title}
          peculiarity={contacts.peculiarity}
          description={contacts.description}
        />
      ))}
    </section>
  );
}

export default Contacts;
