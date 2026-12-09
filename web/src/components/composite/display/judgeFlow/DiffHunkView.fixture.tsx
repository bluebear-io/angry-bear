import { DiffHunkView } from './DiffHunkView'
import { SAMPLE_REVIEW } from './sampleReview'

const [config, loader] = SAMPLE_REVIEW.files

export default {
  WithComments: (
    <div className="max-w-3xl p-4">
      <DiffHunkView path={config.path} {...config.hunks[0]} />
    </div>
  ),
  Modified: (
    <div className="max-w-3xl p-4">
      <DiffHunkView path={loader.path} {...loader.hunks[0]} />
    </div>
  ),
}
