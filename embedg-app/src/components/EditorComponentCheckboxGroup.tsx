import { shallow } from "zustand/shallow";
import { useCurrentMessageStore } from "../state/message";
import Collapsable from "./Collapsable";
import {
  ChevronDownIcon,
  ChevronUpIcon,
  DocumentDuplicateIcon,
  TrashIcon,
} from "@heroicons/react/20/solid";
import EditorInput from "./EditorInput";
import CheckBox from "./CheckBox";

interface Props {
  rootIndex: number;
  rootId: number;
}

export default function EditorComponentCheckboxGroup({
  rootIndex,
  rootId,
}: Props) {
  const componentCount = useCurrentMessageStore(
    (state) => state.components.length
  );

  const component = useCurrentMessageStore(
    (state) => state.components[rootIndex]
  );
  const updateComponent = useCurrentMessageStore(
    (state) => state.updateComponent
  );

  const [moveUp, moveDown, duplicate, remove] = useCurrentMessageStore(
    (state) => [
      state.moveComponentUp,
      state.moveComponentDown,
      state.duplicateComponent,
      state.deleteComponent,
    ],
    shallow
  );

  if (!component || component.type !== 22) {
    return null;
  }

  return (
    <div className="p-3 border-2 border-dark-6 rounded-md bg-dark-3 shadow">
      <Collapsable
        id={`components.${rootId}`}
        validationPathPrefix={`components.${rootIndex}`}
        title={`Checkbox Group`}
        buttons={
          <div className="flex-none text-gray-300 flex items-center space-x-2">
            {rootIndex > 0 && (
              <ChevronUpIcon
                className="h-6 w-6 flex-none"
                role="button"
                onClick={() => moveUp(rootIndex)}
              />
            )}
            {rootIndex < componentCount - 1 && (
              <ChevronDownIcon
                className="h-6 w-6 flex-none"
                role="button"
                onClick={() => moveDown(rootIndex)}
              />
            )}
            {componentCount < 40 && (
              <DocumentDuplicateIcon
                className="h-5 w-5 flex-none"
                role="button"
                onClick={() => duplicate(rootIndex)}
              />
            )}
            <TrashIcon
              className="h-5 w-5 flex-none"
              role="button"
              onClick={() => remove(rootIndex)}
            />
          </div>
        }
      >
        <div className="space-y-4">
          <div className="flex items-center space-x-2">
            <CheckBox
              checked={(component as any).required}
              onChange={(v) => updateComponent(rootIndex, { required: v })}
            />
            <div className="text-gray-300">Required</div>
          </div>
          <EditorInput
            label="Min Values"
            type="number"
            value={((component as any).min_values || 0).toString()}
            onChange={(v) =>
              updateComponent(rootIndex, { min_values: parseInt(v) })
            }
          />
          <EditorInput
            label="Max Values"
            type="number"
            value={((component as any).max_values || 0).toString()}
            onChange={(v) =>
              updateComponent(rootIndex, { max_values: parseInt(v) })
            }
          />
          <div className="space-y-2">
            <div className="text-sm font-bold text-gray-400 uppercase">
              Options
            </div>
            {(component as any).options.map((option: any, i: number) => (
              <div
                key={i}
                className="p-2 border border-dark-5 rounded bg-dark-4 space-y-2"
              >
                <EditorInput
                  label="Label"
                  type="text"
                  value={option.label}
                  onChange={(v) => {
                    const newOptions = [...(component as any).options];
                    newOptions[i] = { ...newOptions[i], label: v };
                    updateComponent(rootIndex, { options: newOptions });
                  }}
                  maxLength={100}
                />
                <EditorInput
                  label="Value"
                  type="text"
                  value={option.value}
                  onChange={(v) => {
                    const newOptions = [...(component as any).options];
                    newOptions[i] = { ...newOptions[i], value: v };
                    updateComponent(rootIndex, { options: newOptions });
                  }}
                  maxLength={100}
                />
              </div>
            ))}
          </div>
        </div>
      </Collapsable>
    </div>
  );
}
