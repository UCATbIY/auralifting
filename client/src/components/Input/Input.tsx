import "./Input.scss";
function Input({ placeholder, type }: { placeholder: string; type: string }) {
  return <input className="input" type={type} placeholder={placeholder} />;
}

export default Input;
