import "./Card.scss";
interface Props {
  title: string;
  peculiarity: string;
  description: string;
}
function Card({ title, peculiarity, description }: Props) {
  return (
    <div className="card">
      <div className="card-line">
        <h3 className="card-title">{title}</h3>
        <span className="card-peculiarity">{peculiarity}</span>
      </div>
      <p className="card-description">{description}</p>
    </div>
  );
}
export default Card;
