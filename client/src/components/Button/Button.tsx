import "./Button.scss";
function Button({ textContent }: { textContent: string }) {
  return <button className="button">{textContent}</button>;
}

export default Button;
